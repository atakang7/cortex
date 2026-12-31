package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"github.com/atakang7/axon/v2"
	"github.com/atakang7/cortex/v2/internal/config"
)

// Model preferences: favourites, the selected model and per-model provider
// routes, persisted as models.json in the user config dir.

// modelPrefs are the user's model choices.
type modelPrefs struct {
	Favorites []string `json:"favorites,omitempty"`
	Provider  string   `json:"provider,omitempty"` // axon endpoint name, e.g. "openrouter"
	Model     string   `json:"model,omitempty"`
	// Route is the OpenRouter provider tag chosen for Model. It is never
	// inferred: "" means no provider was chosen for this model, and OpenRouter's
	// own default routes the request.
	Route string `json:"route,omitempty"`
	// Routes remembers the choice per model, so switching models and back
	// restores each one's provider instead of asking again.
	Routes map[string]string `json:"routes,omitempty"`
	// Browser controls isolated Chrome DevTools MCP browser tools. Nil defaults
	// to enabled when a Chrome MCP server is available on the host.
	Browser *bool `json:"browser,omitempty"`
	// Mentor controls the persistent Frontier Web Mentor bridge (ChatGPT,
	// Claude, Gemini Web). Nil defaults to enabled when mentor-bridge.cjs exists.
	Mentor     *bool  `json:"mentor,omitempty"`
	MentorSite string `json:"mentor_site,omitempty"` // "chatgpt" (default), "claude", "gemini"
	Maximizer  bool   `json:"maximizer,omitempty"`   // 3-judge parallel Ideal Maximizer mode
}

// routeFor is the provider tag remembered for model, or "" when none was
// chosen. The older single-model field counts for the model it belongs to.
func (p modelPrefs) routeFor(model string) string {
	if tag := p.Routes[model]; tag != "" {
		return tag
	}
	if p.Model == model {
		return p.Route
	}
	return ""
}

// setRoute remembers tag as the provider chosen for model. An empty tag
// forgets the choice rather than guessing one.
func (p *modelPrefs) setRoute(model, tag string) {
	p.Model, p.Route = model, tag
	if tag == "" {
		delete(p.Routes, model)
		return
	}
	if p.Routes == nil {
		p.Routes = map[string]string{}
	}
	p.Routes[model] = tag
}

// useRouteFor points the single-model fields at model and its remembered
// provider, so switching models restores that model's route.
func (p *modelPrefs) useRouteFor(model string) {
	p.Model = model
	p.Route = p.routeFor(model)
}

func prefsPath() string {
	if dir := config.UserDir(); dir != "" {
		return filepath.Join(dir, "models.json")
	}
	return ""
}

func loadModelPrefs() modelPrefs {
	var p modelPrefs
	if path := prefsPath(); path != "" {
		if data, err := os.ReadFile(path); err == nil {
			_ = json.Unmarshal(data, &p)
		}
	}
	return p
}

func saveModelPrefs(p modelPrefs) error {
	path := prefsPath()
	if path == "" {
		return fmt.Errorf("no user config directory to save model preferences in")
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	data, err := json.MarshalIndent(p, "", "  ")
	if err != nil {
		return err
	}
	return axon.WriteFileAtomic(path, data)
}

func (p *modelPrefs) setFavorite(id string, on bool) {
	out := p.Favorites[:0:0]
	for _, f := range p.Favorites {
		if f != id {
			out = append(out, f)
		}
	}
	if on {
		out = append(out, id)
	}
	p.Favorites = out
}
