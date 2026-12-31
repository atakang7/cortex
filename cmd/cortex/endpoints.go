package main

import (
	"context"
	"strings"

	"github.com/atakang7/axon/v2"
)

// Endpoint routing: the providers serving one OpenRouter model, their cost
// for this session's usage, and which one to route to.

// modelEndpoint is one provider serving a model, with its expected cost per
// request for this session's usage.
type modelEndpoint struct {
	Provider   string  `json:"provider"`
	Tag        string  `json:"tag"`
	Context    int     `json:"context"`
	Prompt     float64 `json:"prompt"`
	Completion float64 `json:"completion"`
	CacheRead  float64 `json:"cache_read"`
	Caching    bool    `json:"caching"`
	Tools      bool    `json:"tools"`
	Uptime     float64 `json:"uptime"`
	Status     int     `json:"status"`
	Quant      string  `json:"quantization,omitempty"`
	Variable   bool    `json:"variable,omitempty"`
	// Speed is the provider's p90 throughput over the last 30 minutes, in
	// tokens per second; 0 when OpenRouter has no figure.
	Speed      float64 `json:"speed,omitempty"`
	Eligible   bool    `json:"eligible"`
	CostPerReq float64 `json:"cost_per_request"`
}

func fetchEndpoints(ctx context.Context, model string) ([]modelEndpoint, error) {
	var body struct {
		Data struct {
			Endpoints []struct {
				ProviderName string     `json:"provider_name"`
				Tag          string     `json:"tag"`
				Context      int        `json:"context_length"`
				Pricing      rawPricing `json:"pricing"`
				Params       []string   `json:"supported_parameters"`
				Status       int        `json:"status"`
				Uptime30m    *float64   `json:"uptime_last_30m"`
				Implicit     bool       `json:"supports_implicit_caching"`
				Quantization string     `json:"quantization"`
				Throughput   *struct {
					P90 float64 `json:"p90"`
				} `json:"throughput_last_30m"`
			} `json:"endpoints"`
		} `json:"data"`
	}
	if err := getJSON(ctx, openRouterAPI+"/models/"+model+"/endpoints", endpointTimeout, &body); err != nil {
		return nil, err
	}
	var out []modelEndpoint
	for _, e := range body.Data.Endpoints {
		ep := modelEndpoint{Provider: e.ProviderName, Tag: e.Tag, Context: e.Context, Prompt: price(e.Pricing.Prompt),
			Completion: price(e.Pricing.Completion), CacheRead: price(e.Pricing.InputCacheRead), Tools: hasTools(e.Params),
			Status: e.Status, Quant: e.Quantization, Uptime: -1, Variable: e.Pricing.variable()}
		ep.Caching = e.Implicit || ep.CacheRead > 0
		if e.Uptime30m != nil {
			ep.Uptime = *e.Uptime30m
		}
		if e.Throughput != nil {
			ep.Speed = e.Throughput.P90
		}
		if ep.Tag == "" {
			ep.Tag = strings.ToLower(ep.Provider)
		}
		out = append(out, ep)
	}
	return out, nil
}

// usageProfile is what one request of this session costs in tokens.
type usageProfile struct {
	Input, Output float64
	HitRate       float64 // share of input served from the prompt cache
}

// profileOf derives the profile from a session's accounting. Without data it
// assumes a typical agent request: a large, mostly repeated prompt and a
// short reply.
func profileOf(s *axon.Session) usageProfile {
	if s == nil || s.Requests == 0 || s.PromptTokens == 0 {
		// Agent sessions measured 74-84% cache hits (eval, 2026-10-28).
		return usageProfile{Input: 30000, Output: 1500, HitRate: 0.8}
	}
	n := float64(s.Requests)
	return usageProfile{Input: float64(s.PromptTokens) / n, Output: float64(s.CompletionTokens) / n,
		HitRate: min(1, float64(s.CachedTokens)/float64(s.PromptTokens))}
}

// costPerRequest is the expected USD cost of one request on e:
//
//	input × ((1 − h) × prompt + h × cache_read) + output × completion
//
// h is the cache hit rate, taken as zero where the endpoint does not cache.
// Staying on one provider is also what keeps the hit rate high.
func costPerRequest(e modelEndpoint, u usageProfile) float64 {
	h, cache := u.HitRate, e.CacheRead
	if !e.Caching {
		h = 0
	}
	if cache <= 0 {
		cache = e.Prompt
	}
	return u.Input*((1-h)*e.Prompt+h*cache) + u.Output*e.Completion
}

// rankEndpoints fills costs and eligibility and returns the index of the
// cheapest eligible endpoint (tools, context for the budget, up), or -1.
// Ties go to the higher uptime.
func rankEndpoints(eps []modelEndpoint, u usageProfile) int {
	fastest := 0.0
	for i := range eps {
		e := &eps[i]
		e.CostPerReq = costPerRequest(*e, u)
		// An unknown price cannot be ranked, and must never look like zero.
		e.Eligible = !e.Variable && e.Tools && e.Context >= minEndpointContext && e.Status >= 0 && (e.Uptime < 0 || e.Uptime >= 90)
		if e.Eligible && e.Speed > fastest {
			fastest = e.Speed
		}
	}
	// The route is chosen once per session and kept, so the provider's cache
	// keeps serving the growing prefix. When a fast endpoint caches, one that
	// does not is never chosen: it would pay the whole context every request.
	cachingFast := false
	for _, e := range eps {
		if u.HitRate > 0 && e.Eligible && e.Caching && (fastest == 0 || e.Speed >= fastest*minSpeedShare) {
			cachingFast = true
		}
	}
	// Cheapest among the fast: the cheapest endpoint alone was often the
	// slowest. An agent waits on every reply, and a reply's tail speed sets
	// how long a turn takes: on 2026-10-28 MiMo's cheapest provider ran at
	// 13 tokens/s at p90 against 24 for the fastest, and GLM 5.3 Flash's at
	// 23 against 71. Endpoints within minSpeedShare of the fastest p90
	// compete on price; without speed figures, price alone decides.
	best := -1
	for i := range eps {
		e := &eps[i]
		if !e.Eligible || (fastest > 0 && e.Speed < fastest*minSpeedShare) || (cachingFast && !e.Caching) {
			continue
		}
		if best < 0 || e.CostPerReq < eps[best].CostPerReq || (e.CostPerReq == eps[best].CostPerReq && e.Uptime > eps[best].Uptime) {
			best = i
		}
	}
	return best
}

// resolveRoute returns the provider tag to route model to: the one the user
// chose for that model. Nothing is chosen automatically — ranking silently
// moved the user off the provider they had picked whenever another endpoint
// came out cheaper, and the memory of their choice was lost with it. The
// decision stays theirs and is remembered per model.
//
// "" means no choice was stored, so OpenRouter's own default routes the
// request. A provider that is not OpenRouter is never routed.
func resolveRoute(settings axon.Settings, provider, model string, prefs modelPrefs) string {
	if !isOpenRouterEndpoint(settings, provider) || strings.Contains(model, ":") {
		return ""
	}
	return prefs.routeFor(model)
}

func isOpenRouterEndpoint(settings axon.Settings, provider string) bool {
	e, ok := settings.Providers[provider]
	return ok && strings.Contains(e.BaseURL, "openrouter.ai")
}
