package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/atakang7/axon/v2"
	"github.com/atakang7/cortex/v2/internal/config"
)

// The model catalog: OpenRouter lists every model and, per model, every
// provider endpoint with its prices. Cortex picks from that directly, so the
// config no longer has to name models. Choices (favourites, the selected
// model, the provider route) live in models.json next to config.yaml.

const (
	openRouterAPI   = "https://openrouter.ai/api/v1"
	catalogTTL      = 6 * time.Hour
	catalogTimeout  = 15 * time.Second
	endpointTimeout = 8 * time.Second
	// minEndpointContext keeps endpoints that fit the agent's 70K input
	// budget plus a long reply.
	minEndpointContext = 100000
)

// catalogModel is one OpenRouter model. Prices are USD per token.
type catalogModel struct {
	ID         string  `json:"id"`
	Name       string  `json:"name"`
	Context    int     `json:"context"`
	Prompt     float64 `json:"prompt"`
	Completion float64 `json:"completion"`
	CacheRead  float64 `json:"cache_read"`
	Tools      bool    `json:"tools"`
	Vision     bool    `json:"vision,omitempty"`
	// Variable marks router models (openrouter/auto, …) priced "-1": they
	// bill whatever model they route to, so they are never free.
	Variable bool `json:"variable,omitempty"`
}

type rawArchitecture struct {
	Modality        string   `json:"modality"`
	InputModalities []string `json:"input_modalities"`
}

func (a rawArchitecture) vision() bool {
	for _, m := range a.InputModalities {
		if strings.EqualFold(m, "image") {
			return true
		}
	}
	left, _, _ := strings.Cut(strings.ToLower(a.Modality), "->")
	return strings.Contains(left, "image")
}

type rawPricing struct {
	Prompt         string `json:"prompt"`
	Completion     string `json:"completion"`
	InputCacheRead string `json:"input_cache_read"`
}

func price(s string) float64 {
	f, _ := strconv.ParseFloat(s, 64)
	if f < 0 { // OpenRouter uses -1 for "variable" router pricing; see variable
		return 0
	}
	return f
}

// variable reports router pricing: the cost is the routed model's, unknown here.
func (p rawPricing) variable() bool {
	in, _ := strconv.ParseFloat(p.Prompt, 64)
	out, _ := strconv.ParseFloat(p.Completion, 64)
	return in < 0 || out < 0
}

func hasTools(params []string) bool {
	for _, p := range params {
		if p == "tools" {
			return true
		}
	}
	return false
}

// loadCatalog returns OpenRouter's model list, from a cache younger than
// catalogTTL when there is one, refreshed otherwise. A failed refresh falls
// back to a stale cache rather than an empty picker.
func loadCatalog(ctx context.Context) ([]catalogModel, error) {
	cache := ""
	if dir := config.UserDir(); dir != "" {
		cache = filepath.Join(dir, "catalog-v3.json") // v3 records vision input modality
	}
	var cached struct {
		Fetched time.Time      `json:"fetched"`
		Models  []catalogModel `json:"models"`
	}
	if cache != "" {
		if data, err := os.ReadFile(cache); err == nil && json.Unmarshal(data, &cached) == nil && time.Since(cached.Fetched) < catalogTTL && len(cached.Models) > 0 {
			return cached.Models, nil
		}
	}
	models, err := fetchCatalog(ctx)
	if err != nil {
		if len(cached.Models) > 0 {
			return cached.Models, nil
		}
		return nil, err
	}
	if cache != "" {
		cached.Fetched, cached.Models = time.Now(), models
		if data, err := json.Marshal(cached); err == nil {
			_ = os.MkdirAll(filepath.Dir(cache), 0o755)
			_ = axon.WriteFileAtomic(cache, data)
		}
	}
	return models, nil
}

func fetchCatalog(ctx context.Context) ([]catalogModel, error) {
	var body struct {
		Data []struct {
			ID            string          `json:"id"`
			Name          string          `json:"name"`
			ContextLength int             `json:"context_length"`
			Pricing       rawPricing      `json:"pricing"`
			Params        []string        `json:"supported_parameters"`
			Architecture  rawArchitecture `json:"architecture"`
		} `json:"data"`
	}
	if err := getJSON(ctx, openRouterAPI+"/models", catalogTimeout, &body); err != nil {
		return nil, err
	}
	out := make([]catalogModel, 0, len(body.Data))
	for _, m := range body.Data {
		out = append(out, catalogModel{ID: m.ID, Name: m.Name, Context: m.ContextLength,
			Prompt: price(m.Pricing.Prompt), Completion: price(m.Pricing.Completion), CacheRead: price(m.Pricing.InputCacheRead), Tools: hasTools(m.Params),
			Vision: m.Architecture.vision(), Variable: m.Pricing.variable()})
	}
	return out, nil
}

// cachedCatalogModels reads the on-disk catalog without making a network call,
// so bridge state queries never block on OpenRouter.
func cachedCatalogModels() []catalogModel {
	dir := config.UserDir()
	if dir == "" {
		return nil
	}
	var cached struct {
		Models []catalogModel `json:"models"`
	}
	if data, err := os.ReadFile(filepath.Join(dir, "catalog-v3.json")); err == nil && json.Unmarshal(data, &cached) == nil {
		return cached.Models
	}
	return nil
}

// modelSupportsVision reports whether provider/model accepts image parts.
// On OpenRouter, the catalog's input_modalities is authoritative when cached;
// anything not in it is treated as text-only (no guessing from names).
func modelSupportsVision(settings axon.Settings, provider, model string) bool {
	if model == "" {
		return false
	}
	if isOpenRouterEndpoint(settings, provider) {
		base, _, _ := strings.Cut(model, ":")
		for _, m := range cachedCatalogModels() {
			if m.ID == model || m.ID == base {
				return m.Vision
			}
		}
	}
	return false
}

// isFree reports a model OpenRouter serves at no charge (":free" variants and
// zero-priced models). Routers with variable pricing bill the model they pick.
func isFree(m catalogModel) bool {
	return !m.Variable && (strings.HasSuffix(m.ID, ":free") || (m.Prompt == 0 && m.Completion == 0))
}

// freeModels are every free model, tools or not: the pruner only needs JSON.
func freeModels(models []catalogModel) []catalogModel {
	var out []catalogModel
	for _, m := range models {
		if isFree(m) {
			out = append(out, m)
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out
}

// searchCatalog returns tool-capable models matching every word of query
// (only free ones when freeOnly), favourites first, then by name; at most
// limit. The limit used to be 60, which cut the list off before most free
// models in alphabetical order.
func searchCatalog(models []catalogModel, query string, favorites []string, limit int, freeOnly ...bool) []catalogModel {
	fav := map[string]bool{}
	for _, f := range favorites {
		fav[f] = true
	}
	words := strings.Fields(strings.ToLower(query))
	var out []catalogModel
	for _, m := range models {
		if !m.Tools || (len(freeOnly) > 0 && freeOnly[0] && !isFree(m)) {
			continue
		}
		hay := strings.ToLower(m.ID + " " + m.Name)
		ok := true
		for _, w := range words {
			if !strings.Contains(hay, w) {
				ok = false
				break
			}
		}
		if ok {
			out = append(out, m)
		}
	}
	sort.SliceStable(out, func(i, j int) bool {
		if fav[out[i].ID] != fav[out[j].ID] {
			return fav[out[i].ID]
		}
		return out[i].Name < out[j].Name
	})
	if len(out) > limit {
		out = out[:limit]
	}
	return out
}

// minSpeedShare is how close to the fastest endpoint's p90 throughput an
// endpoint must be to be chosen by price.
const minSpeedShare = 0.6

func getJSON(ctx context.Context, url string, timeout time.Duration, into any) error {
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return err
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("%s: %s", url, resp.Status)
	}
	return json.NewDecoder(resp.Body).Decode(into)
}
