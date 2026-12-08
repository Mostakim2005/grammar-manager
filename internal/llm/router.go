package llm

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/Mostakim2005/grammar-manager/internal/config"
)

const maxLLMResponseBytes int64 = 2 << 20

var defaultClient = &http.Client{
	CheckRedirect: func(req *http.Request, via []*http.Request) error {
		if len(via) >= 5 {
			return errors.New("stopped after 5 redirects")
		}
		if len(via) > 0 && !strings.EqualFold(req.URL.Host, via[0].URL.Host) {
			return errors.New("refusing cross-host redirect")
		}
		return nil
	},
}

// ValidateBaseURL verifies that raw is an http or https URL with a non-empty host.
func ValidateBaseURL(raw string) error {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return errors.New("baseUrl is required")
	}
	u, err := url.Parse(trimmed)
	if err != nil {
		return fmt.Errorf("invalid baseUrl: %w", err)
	}
	scheme := strings.ToLower(u.Scheme)
	if scheme != "http" && scheme != "https" {
		return fmt.Errorf("unsupported baseUrl scheme %q (expected http or https)", u.Scheme)
	}
	if strings.TrimSpace(u.Host) == "" {
		return errors.New("baseUrl host is required")
	}
	return nil
}

const incompatibleSentinel = "ERROR_TEXT_INCOMPATIBLE_WITH_REQUEST"

// ErrIncompatibleText indicates the model flagged the selection as unsuitable for grammar editing.
var ErrIncompatibleText = errors.New("selected text is incompatible with grammar correction")

// Router calls OpenAI-compatible chat completion endpoints with ordered fallback.
type Router struct {
	Client *http.Client
}

type chatRequest struct {
	Model       string        `json:"model"`
	Messages    []chatMessage `json:"messages"`
	Temperature float64       `json:"temperature"`
}

type chatMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type chatResponse struct {
	Choices []struct {
		Message chatMessage `json:"message"`
	} `json:"choices"`
}

// FixGrammar tries the active provider first, then any configured fallback providers.
func (r *Router) FixGrammar(ctx context.Context, cfg config.Config, input string) (string, string, error) {
	order := buildAttemptOrder(cfg)
	if len(order) == 0 {
		return "", "", errors.New("no provider profiles configured")
	}

	var errs []string
	for _, p := range order {
		out, err := r.callProfile(ctx, p, cfg.SystemPrompt, input)
		if err == nil && strings.TrimSpace(out) != "" {
			if strings.TrimSpace(out) == incompatibleSentinel {
				return "", p.Name, ErrIncompatibleText
			}
			return out, p.Name, nil
		}
		if err == nil {
			err = errors.New("empty response")
		}
		errs = append(errs, fmt.Sprintf("%s: %v", p.Name, err))
	}
	return "", "", fmt.Errorf("all providers failed (%s)", strings.Join(errs, "; "))
}

// TestConnection verifies a single provider profile responds to a minimal chat completion request.
func (r *Router) TestConnection(ctx context.Context, p config.ProviderProfile) (time.Duration, error) {
	if strings.TrimSpace(p.BaseURL) == "" {
		return 0, errors.New("baseUrl is required")
	}
	if strings.TrimSpace(p.Model) == "" {
		return 0, errors.New("model is required")
	}
	start := time.Now()
	out, err := r.callProfile(ctx, p, "Reply with OK.", "ping")
	elapsed := time.Since(start)
	if err != nil {
		return elapsed, err
	}
	if strings.TrimSpace(out) == "" {
		return elapsed, errors.New("provider returned empty content")
	}
	return elapsed, nil
}

func buildAttemptOrder(cfg config.Config) []config.ProviderProfile {
	byName := make(map[string]config.ProviderProfile, len(cfg.Providers))
	for _, p := range cfg.Providers {
		byName[p.Name] = p
	}
	seen := make(map[string]bool)
	var out []config.ProviderProfile

	add := func(name string) {
		if p, ok := byName[name]; ok && !seen[name] {
			seen[name] = true
			out = append(out, p)
		}
	}
	add(cfg.ActiveProvider)
	for _, name := range cfg.FallbackOrder {
		add(name)
	}
	if len(out) == 0 && len(cfg.Providers) > 0 {
		for _, p := range cfg.Providers {
			add(p.Name)
		}
	}
	return out
}

func (r *Router) callProfile(ctx context.Context, p config.ProviderProfile, sysPrompt, input string) (string, error) {
	if err := ValidateBaseURL(p.BaseURL); err != nil {
		return "", err
	}
	timeout := time.Duration(p.Timeout) * time.Second
	if timeout <= 0 {
		timeout = 15 * time.Second
	}
	reqCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	payload := chatRequest{
		Model: p.Model,
		Messages: []chatMessage{
			{Role: "system", Content: sysPrompt},
			{Role: "user", Content: input},
		},
		Temperature: 0.1,
	}
	body, err := json.Marshal(payload)
	if err != nil {
		return "", err
	}

	endpoint := strings.TrimRight(p.BaseURL, "/") + "/chat/completions"
	req, err := http.NewRequestWithContext(reqCtx, http.MethodPost, endpoint, bytes.NewReader(body))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/json")
	if p.APIKey != "" {
		req.Header.Set("Authorization", "Bearer "+p.APIKey)
	}

	client := r.Client
	if client == nil {
		client = defaultClient
	}
	resp, err := client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		errBody, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
		snippet := strings.Join(strings.Fields(string(errBody)), " ")
		if snippet != "" {
			return "", fmt.Errorf("HTTP %d: %s", resp.StatusCode, snippet)
		}
		return "", fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	var parsed chatResponse
	if err := json.NewDecoder(io.LimitReader(resp.Body, maxLLMResponseBytes)).Decode(&parsed); err != nil {
		return "", err
	}
	if len(parsed.Choices) == 0 {
		return "", errors.New("empty choices")
	}
	return strings.TrimSpace(parsed.Choices[0].Message.Content), nil
}
