package llm

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/tmc/langchaingo/llms"
)

func TestIsOpenAITextModelKeepsChatCompatibleModels(t *testing.T) {
	tests := []struct {
		id   string
		want bool
	}{
		{id: "gpt-5.5", want: true},
		{id: "gpt-5.5-pro", want: false},
		{id: "gpt-5.4", want: true},
		{id: "gpt-5.4-pro", want: false},
		{id: "gpt-5.4-mini", want: true},
		{id: "gpt-5.4-nano", want: true},
		{id: "gpt-5.2", want: true},
		{id: "gpt-5.2-pro", want: false},
		{id: "gpt-5.1", want: true},
		{id: "gpt-5", want: true},
		{id: "gpt-5-pro", want: false},
		{id: "gpt-5-mini", want: true},
		{id: "gpt-5-nano", want: true},
		{id: "gpt-5.3-chat", want: true},
		{id: "gpt-5.2-chat", want: true},
		{id: "gpt-4", want: false},
		{id: "gpt-4.1", want: true},
		{id: "gpt-4.1-mini", want: true},
		{id: "gpt-4o", want: true},
		{id: "gpt-4o-mini", want: true},
		{id: "o3", want: true},
		{id: "gpt-5.4-2026-03-05", want: false},
		{id: "gpt-4.1-2025-04-14", want: false},
		{id: "gpt-4.1-nano", want: false},
		{id: "gpt-4.1-nano-2025-04-14", want: false},
		{id: "gpt-4o-2024-11-20", want: false},
		{id: "gpt-4-0613", want: false},
		{id: "gpt-4.5-preview", want: false},
		{id: "gpt-4-turbo", want: false},
		{id: "gpt-4-turbo-preview", want: false},
		{id: "gpt-3.5-turbo", want: false},
		{id: "gpt-3.5-turbo-0125", want: false},
		{id: "gpt-5.1-chat", want: false},
		{id: "gpt-5.1-chat-latest", want: false},
		{id: "gpt-5-chat", want: false},
		{id: "gpt-5-chat-latest", want: false},
		{id: "chat-latest", want: false},
		{id: "chatgpt-4o", want: false},
		{id: "o1", want: false},
		{id: "o1-2024-12-17", want: false},
		{id: "o1-mini", want: false},
		{id: "o1-preview", want: false},
		{id: "o1-pro", want: false},
		{id: "o1-pro-2025-03-19", want: false},
		{id: "o3-2025-04-16", want: false},
		{id: "o3-mini", want: false},
		{id: "o3-pro", want: false},
		{id: "o3-pro-2025-06-10", want: false},
		{id: "o4-mini", want: false},
		{id: "o4-mini-deep-research", want: false},
		{id: "gpt-5.3", want: true},
		{id: "gpt-4o-realtime-preview", want: false},
		{id: "gpt-image-1", want: false},
		{id: "gpt-5.2-codex", want: false},
		{id: "gpt-4.1-nano-search-preview", want: false},
		{id: "gpt-4o-search-api", want: false},
		{id: "text-embedding-3-large", want: false},
		{id: "computer-use-preview", want: false},
		{id: "babbage-002", want: false},
		{id: "davinci-002", want: false},
		{id: "codex-mini-latest", want: false},
	}

	for _, tt := range tests {
		t.Run(tt.id, func(t *testing.T) {
			if got := isOpenAITextModel(tt.id); got != tt.want {
				t.Fatalf("isOpenAITextModel(%q) = %t; want %t", tt.id, got, tt.want)
			}
		})
	}
}

func TestSetupModelOptionsFiltersBlockedOpenAIModels(t *testing.T) {
	cfg := defaultAppConfig()
	cfg.LLM.Model = "chat-latest"
	fetched := map[string][]string{
		"openai": {
			"gpt-4.1",
			"gpt-4",
			"gpt-5.4-pro",
			"gpt-5-pro",
			"gpt-4o",
			"gpt-4o-2024-11-20",
			"gpt-4.1-nano",
			"gpt-4.1-nano-2025-04-14",
			"gpt-4.5-preview",
			"gpt-4-turbo",
			"gpt-3.5-turbo",
			"chat-latest",
			"gpt-5.1-chat",
			"gpt-5-chat-latest",
			"o1",
			"o1-pro",
			"o1-pro-2025-03-19",
			"o1-2024-12-17",
			"o3",
			"o3-2025-04-16",
			"o3-pro",
			"o3-pro-2025-06-10",
			"o3-mini",
			"o4-mini",
		},
	}

	got := setupModelOptions("openai", &cfg, fetched)
	for _, model := range []string{
		"gpt-4o-2024-11-20",
		"gpt-4",
		"gpt-5.4-pro",
		"gpt-5-pro",
		"gpt-4.1-nano",
		"gpt-4.1-nano-2025-04-14",
		"gpt-4.5-preview",
		"gpt-4-turbo",
		"gpt-3.5-turbo",
		"chat-latest",
		"gpt-5.1-chat",
		"gpt-5-chat-latest",
		"o1",
		"o1-pro",
		"o1-pro-2025-03-19",
		"o1-2024-12-17",
		"o3-2025-04-16",
		"o3-pro",
		"o3-pro-2025-06-10",
		"o3-mini",
		"o4-mini",
	} {
		if slices.Contains(got, model) {
			t.Fatalf("setupModelOptions(openai, ...) included blocked model %q in %#v", model, got)
		}
	}
	for _, model := range []string{"gpt-4.1", "gpt-4o", "o3", manualModelOption} {
		if !slices.Contains(got, model) {
			t.Fatalf("setupModelOptions(openai, ...) omitted usable model %q from %#v", model, got)
		}
	}
}

func TestSetupModelOptionsPrioritizesRecommendedOpenAIModels(t *testing.T) {
	cfg := defaultAppConfig()
	fetched := map[string][]string{
		"openai": {
			"gpt-5.5",
			"gpt-5-nano",
			"gpt-4o",
			"gpt-5.4-mini",
			"gpt-4o-mini",
			"gpt-5.4-nano",
		},
	}

	got := setupModelOptions("openai", &cfg, fetched)
	assertStringSliceEqual(t, got[:4], []string{
		"gpt-4o-mini",
		"gpt-5.4-mini",
		"gpt-5.4-nano",
		"gpt-4o",
	})
}

func TestModelIDFromOptionReturnsDisplayID(t *testing.T) {
	tests := []struct {
		option string
		want   string
	}{
		{
			option: "gpt-4o-2024-11-20 (aliases: gpt-4o)",
			want:   "gpt-4o-2024-11-20",
		},
		{
			option: "gemini-flash-lite-preview -> gemini-3.1-flash-lite",
			want:   "gemini-flash-lite-preview",
		},
		{
			option: manualModelOption,
			want:   manualModelOption,
		},
	}

	for _, tt := range tests {
		t.Run(tt.option, func(t *testing.T) {
			if got := ModelIDFromOption(tt.option); got != tt.want {
				t.Fatalf("ModelIDFromOption(%q) = %q, want %q", tt.option, got, tt.want)
			}
		})
	}
}

func TestModelRunIDFromOptionReturnsRunnableID(t *testing.T) {
	tests := []struct {
		option string
		want   string
	}{
		{
			option: "gpt-4o-2024-11-20 (aliases: gpt-4o)",
			want:   "gpt-4o-2024-11-20",
		},
		{
			option: "gemini-flash-lite-preview -> gemini-3.1-flash-lite",
			want:   "gemini-3.1-flash-lite",
		},
		{
			option: manualModelOption,
			want:   manualModelOption,
		},
	}

	for _, tt := range tests {
		t.Run(tt.option, func(t *testing.T) {
			if got := ModelRunIDFromOption(tt.option); got != tt.want {
				t.Fatalf("ModelRunIDFromOption(%q) = %q, want %q", tt.option, got, tt.want)
			}
		})
	}
}

func TestModelOptionIDsIncludesAliasesAndAliasTargets(t *testing.T) {
	assertStringSliceEqual(t,
		ModelOptionIDs("gpt-4o-2024-11-20 (aliases: gpt-4o, gpt-4o-latest)"),
		[]string{"gpt-4o-2024-11-20", "gpt-4o", "gpt-4o-latest"},
	)
	assertStringSliceEqual(t,
		ModelOptionIDs("gemini-flash-lite-preview -> gemini-3.1-flash-lite"),
		[]string{"gemini-flash-lite-preview", "gemini-3.1-flash-lite"},
	)
}

func TestAvailableLLMModelsDedupesAliasesAndLabelsThem(t *testing.T) {
	available := newAvailableLLMModels([]llmModelInfo{
		{ID: "gpt-5.5-latest", AliasTarget: "gpt-5.5"},
		{ID: "gpt-5.5"},
		{ID: "gpt-4.1"},
	})

	assertStringSliceEqual(t, available.IDs(), []string{"gpt-5.5", "gpt-4.1"})
	assertStringSliceEqual(t, available.OptionLabels(), []string{
		"gpt-5.5 (aliases: gpt-5.5-latest)",
		"gpt-4.1",
	})
}

func TestSetupModelOptionsDedupesCurrentAliasFromFetchedLabels(t *testing.T) {
	cfg := defaultAppConfig()
	cfg.LLM.Model = "gpt-5.5-latest"
	fetched := map[string][]string{
		"openai": {"gpt-5.5 (aliases: gpt-5.5-latest)"},
	}

	got := setupModelOptions("openai", &cfg, fetched)
	assertStringSliceEqual(t, got, []string{
		"gpt-5.5 (aliases: gpt-5.5-latest)",
		manualModelOption,
	})
}

func TestAvailableLLMModelsUsesAliasTargetWhenCanonicalIsMissing(t *testing.T) {
	available := newAvailableLLMModels([]llmModelInfo{
		{ID: "gemini-flash-lite-preview", AliasTarget: "gemini-3.1-flash-lite"},
	})

	assertStringSliceEqual(t, available.IDs(), []string{"gemini-3.1-flash-lite"})
	assertStringSliceEqual(t, available.OptionLabels(), []string{"gemini-flash-lite-preview -> gemini-3.1-flash-lite"})
}

func TestAvailableLLMModelsRunIDForResolvesAliases(t *testing.T) {
	available := newAvailableLLMModels([]llmModelInfo{
		{ID: "gemini-flash-lite-preview", AliasTarget: "gemini-3.1-flash-lite"},
		{ID: "gemini-3.1-flash-lite"},
		{ID: "gemini-3-pro-preview"},
	})

	tests := map[string]string{
		"gemini-flash-lite-preview":                          "gemini-3.1-flash-lite",
		"gemini-flash-lite-preview -> gemini-3.1-flash-lite": "gemini-3.1-flash-lite",
		"gemini-3.1-flash-lite":                              "gemini-3.1-flash-lite",
		"gemini-3-pro-preview":                               "gemini-3-pro-preview",
		"custom-model":                                       "custom-model",
	}
	for input, want := range tests {
		if got := available.RunIDFor(input); got != want {
			t.Fatalf("RunIDFor(%q) = %q, want %q", input, got, want)
		}
	}
}

func TestAvailableLLMModelsDedupesGeminiResourceAliasTargets(t *testing.T) {
	available := newAvailableLLMModels([]llmModelInfo{
		{ID: "gemini-flash-lite-preview", AliasTarget: geminiModelAliasTarget("models/gemini-flash-lite-preview", "models/gemini-3.1-flash-lite")},
		{ID: "gemini-3.1-flash-lite"},
	})

	assertStringSliceEqual(t, available.IDs(), []string{"gemini-3.1-flash-lite"})
	assertStringSliceEqual(t, available.OptionLabels(), []string{"gemini-3.1-flash-lite (aliases: gemini-flash-lite-preview)"})
}

func TestGeminiModelAliasTargetNormalizesResourceNames(t *testing.T) {
	tests := []struct {
		name        string
		id          string
		baseModelID string
		want        string
	}{
		{
			name:        "plain base model",
			id:          "gemini-flash-lite-preview",
			baseModelID: "gemini-3.1-flash-lite",
			want:        "gemini-3.1-flash-lite",
		},
		{
			name:        "models resource base model",
			id:          "gemini-flash-lite-preview",
			baseModelID: "models/gemini-3.1-flash-lite",
			want:        "gemini-3.1-flash-lite",
		},
		{
			name:        "full publisher resource base model",
			id:          "models/gemini-flash-lite-preview",
			baseModelID: "publishers/google/models/gemini-3.1-flash-lite",
			want:        "gemini-3.1-flash-lite",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := geminiModelAliasTarget(tt.id, tt.baseModelID); got != tt.want {
				t.Fatalf("geminiModelAliasTarget(%q, %q) = %q, want %q", tt.id, tt.baseModelID, got, tt.want)
			}
		})
	}
}

func assertStringSliceEqual(t *testing.T, got []string, want []string) {
	t.Helper()
	if len(got) != len(want) {
		t.Fatalf("slice len = %d (%#v), want %d (%#v)", len(got), got, len(want), want)
	}
	for i := range got {
		if got[i] != want[i] {
			t.Fatalf("slice[%d] = %q in %#v, want %q in %#v", i, got[i], got, want[i], want)
		}
	}
}

func TestIsGeminiTextModelFiltersNonTextFamilies(t *testing.T) {
	tests := []struct {
		name        string
		id          string
		displayName string
		description string
		want        bool
	}{
		{
			name:        "text model",
			id:          "gemini-3.1-pro-preview",
			displayName: "Gemini 3.1 Pro Preview",
			description: "General purpose reasoning model.",
			want:        true,
		},
		{
			name:        "preview model without replacement",
			id:          "gemini-3-flash-preview",
			displayName: "Gemini 3 Flash Preview",
			description: "General purpose reasoning model.",
			want:        true,
		},
		{
			name:        "stable replacement model",
			id:          "gemini-3.1-flash-lite",
			displayName: "Gemini 3.1 Flash-Lite",
			description: "General purpose model.",
			want:        true,
		},
		{
			name:        "preview model with replacement",
			id:          "gemini-3.1-flash-lite-preview",
			displayName: "Gemini 3.1 Flash-Lite Preview",
			description: "General purpose model.",
			want:        false,
		},
		{
			name:        "deprecated preview model",
			id:          "gemini-3-pro-preview",
			displayName: "Gemini 3 Pro Preview",
			description: "General purpose reasoning model.",
			want:        false,
		},
		{
			name:        "deprecated stable flash lite model",
			id:          "gemini-2.5-flash-lite",
			displayName: "Gemini 2.5 Flash-Lite",
			description: "General purpose model.",
			want:        false,
		},
		{
			name:        "deprecated stable flash model",
			id:          "gemini-2.5-flash",
			displayName: "Gemini 2.5 Flash",
			description: "General purpose model.",
			want:        false,
		},
		{
			name:        "deprecated stable pro model",
			id:          "gemini-2.5-pro",
			displayName: "Gemini 2.5 Pro",
			description: "General purpose model.",
			want:        false,
		},
		{
			name:        "legacy latest alias",
			id:          "gemini-flash-latest",
			displayName: "Gemini Flash Latest",
			description: "General purpose model.",
			want:        false,
		},
		{
			name:        "nano banana image model",
			id:          "gemini-3.1-flash-lite-image",
			displayName: "Nano Banana",
			description: "Native image generation and editing model.",
			want:        false,
		},
		{
			name:        "embedding model",
			id:          "gemini-embedding-001",
			displayName: "Gemini Embedding",
			description: "Embeddings for semantic retrieval.",
			want:        false,
		},
		{
			name:        "video model",
			id:          "veo-3.1-generate-preview",
			displayName: "Veo 3.1",
			description: "Video generation model.",
			want:        false,
		},
		{
			name:        "text to speech model",
			id:          "gemini-2.5-pro-tts",
			displayName: "Gemini 2.5 Pro TTS",
			description: "Text-to-speech generation model.",
			want:        false,
		},
		{
			name:        "robotics model",
			id:          "gemini-robotics-er-1.5-preview",
			displayName: "Gemini Robotics-ER 1.5",
			description: "Vision-language model for robotics.",
			want:        false,
		},
		{
			name:        "computer use model",
			id:          "gemini-2.5-computer-use-preview-10-2025",
			displayName: "Gemini 2.5 Computer Use",
			description: "Requires the Computer Use tool.",
			want:        false,
		},
		{
			name:        "unavailable legacy flash model",
			id:          "gemini-2.0-flash-001",
			displayName: "Gemini 2.0 Flash",
			description: "Legacy model.",
			want:        false,
		},
		{
			name:        "unavailable legacy flash lite model",
			id:          "gemini-2.0-flash-lite",
			displayName: "Gemini 2.0 Flash Lite",
			description: "Legacy model.",
			want:        false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := isGeminiTextModel(tt.id, tt.displayName, tt.description)
			if got != tt.want {
				t.Fatalf("isGeminiTextModel(%q, %q, %q) = %t, want %t", tt.id, tt.displayName, tt.description, got, tt.want)
			}
		})
	}
}

func TestIsOpenRouterChatModelFiltersNonChatFamilies(t *testing.T) {
	tests := []struct {
		name string
		id   string
		want bool
	}{
		{name: "openai chat model", id: "openai/gpt-4o", want: true},
		{name: "anthropic chat model", id: "deepseek/deepseek-v4-flash", want: true},
		{name: "deepseek chat model", id: "deepseek/deepseek-chat", want: true},
		{name: "meta chat model", id: "meta-llama/llama-3.3-70b-instruct", want: true},
		{name: "google chat model", id: "google/gemini-3.1-flash-lite", want: true},
		{name: "embedding model", id: "openai/text-embedding-3-large", want: false},
		{name: "moderation model", id: "openai/omni-moderation-latest", want: false},
		{name: "image model", id: "openai/dall-e-3", want: false},
		{name: "whisper model", id: "openai/whisper-1", want: false},
		{name: "tts model", id: "openai/tts-1", want: false},
		{name: "video model", id: "google/veo-3.1-generate-preview", want: false},
		{name: "janus embed model", id: "deepseek/deepseek-ai/deepseek-janus-pro", want: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := isOpenRouterChatModel(tt.id)
			if got != tt.want {
				t.Fatalf("isOpenRouterChatModel(%q) = %t, want %t", tt.id, got, tt.want)
			}
		})
	}
}

func TestIsCheaperInferenceChatModelFiltersByTypeAndEndpoint(t *testing.T) {
	chat := []string{"/v1/chat/completions", "/v1/completions", "/v1/responses", "/v1/messages"}
	tests := []struct {
		name      string
		modelType string
		endpoints []string
		want      bool
	}{
		{name: "text chat model", modelType: "text", endpoints: chat, want: true},
		{name: "responses only text model", modelType: "text", endpoints: []string{"/v1/responses"}, want: false},
		{name: "embedding model", modelType: "embedding", endpoints: []string{"/v1/embeddings"}, want: false},
		{name: "image model", modelType: "image", endpoints: []string{"/v1/images/generations"}, want: false},
		{name: "speech model", modelType: "speech", endpoints: nil, want: false},
		{name: "missing type", modelType: "", endpoints: chat, want: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := isCheaperInferenceChatModel(tt.modelType, tt.endpoints)
			if got != tt.want {
				t.Fatalf("isCheaperInferenceChatModel(%q, %#v) = %t, want %t", tt.modelType, tt.endpoints, got, tt.want)
			}
		})
	}
}

func TestCheaperInferenceModelDiscoveryUsesConfiguredAuthentication(t *testing.T) {
	tests := []struct {
		name string
		auth LLMAuthConfig
		want string
	}{
		{name: "environment", auth: LLMAuthConfig{Mode: llmAuthModeEnv, EnvVar: "CHEAPERINFERENCE_API_KEY"}, want: "env-token"},
		{name: "literal", auth: LLMAuthConfig{Mode: llmAuthModeLiteral, Value: "literal-token"}, want: "literal-token"},
		{name: "command", auth: LLMAuthConfig{Mode: llmAuthModeCommand, Command: "printf command-token"}, want: "command-token"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv("CHEAPERINFERENCE_API_KEY", "env-token")
			var requests atomic.Int32
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				requests.Add(1)
				if r.Method != http.MethodGet || r.URL.Path != "/custom/v1/models" {
					t.Errorf("request = %s %s, want GET /custom/v1/models", r.Method, r.URL.Path)
				}
				if got := r.Header.Get("Authorization"); got != "Bearer "+tt.want {
					t.Errorf("Authorization = %q, want Bearer %s", got, tt.want)
				}
				w.Header().Set("Content-Type", "application/json")
				_, _ = fmt.Fprint(w, `{"data":[
					{"id":" z-model ","type":"text","supported_endpoints":["/v1/chat/completions"]},
					{"id":"a-model","type":"text","supported_endpoints":["/v1/chat/completions"]},
					{"id":"a-model","type":"text","supported_endpoints":["/v1/chat/completions"]},
					{"id":"embedding","type":"embedding","supported_endpoints":["/v1/chat/completions"]},
					{"id":"responses-only","type":"text","supported_endpoints":["/v1/responses"]},
					{"id":"  ","type":"text","supported_endpoints":["/v1/chat/completions"]}
				]}`)
			}))
			defer server.Close()

			cfg := defaultAppConfig()
			cfg.LLM.Enabled = true
			cfg.LLM.Provider = "cheaperinference"
			cfg.LLM.Auth = LLMAuthConfig{}
			provider := cfg.LLM.Providers["cheaperinference"]
			provider.Endpoint = server.URL + "/custom/v1/"
			provider.Auth = tt.auth
			cfg.LLM.Providers["cheaperinference"] = provider

			infos, err := fetchAvailableLLMModelInfos(context.Background(), cfg)
			if err != nil {
				t.Fatalf("fetchAvailableLLMModelInfos() error = %v", err)
			}
			var ids []string
			for _, info := range infos {
				ids = append(ids, info.ID)
			}
			if want := []string{"a-model", "z-model"}; !slices.Equal(ids, want) {
				t.Errorf("model IDs = %q, want %q", ids, want)
			}
			if got := requests.Load(); got != 1 {
				t.Errorf("requests = %d, want 1", got)
			}
		})
	}
}

func TestCheaperInferenceModelDiscoveryReportsHTTPFailure(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "forbidden", http.StatusForbidden)
	}))
	defer server.Close()

	cfg := defaultAppConfig()
	cfg.LLM.Enabled = true
	cfg.LLM.Provider = "cheaperinference"
	cfg.LLM.Auth = LLMAuthConfig{}
	provider := cfg.LLM.Providers["cheaperinference"]
	provider.Endpoint = server.URL
	provider.Auth = LLMAuthConfig{Mode: llmAuthModeLiteral, Value: "test-token"}
	cfg.LLM.Providers["cheaperinference"] = provider

	_, err := fetchAvailableLLMModelInfos(context.Background(), cfg)
	if err == nil || !strings.Contains(err.Error(), "403") {
		t.Fatalf("fetchAvailableLLMModelInfos() error = %v, want HTTP 403", err)
	}
}

func TestCheaperInferenceModelDiscoveryRequiresCredential(t *testing.T) {
	t.Setenv("CHEAPERINFERENCE_API_KEY", "")
	var requests atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests.Add(1)
	}))
	defer server.Close()

	cfg := defaultAppConfig()
	cfg.LLM.Enabled = true
	cfg.LLM.Provider = "cheaperinference"
	cfg.LLM.Auth = LLMAuthConfig{}
	provider := cfg.LLM.Providers["cheaperinference"]
	provider.Endpoint = server.URL
	provider.Auth = LLMAuthConfig{Mode: llmAuthModeEnv, EnvVar: "CHEAPERINFERENCE_API_KEY"}
	cfg.LLM.Providers["cheaperinference"] = provider

	_, err := fetchAvailableLLMModelInfos(context.Background(), cfg)
	if err == nil {
		t.Fatal("fetchAvailableLLMModelInfos() succeeded without a credential")
	}
	if got := requests.Load(); got != 0 {
		t.Errorf("requests = %d, want 0 without a credential", got)
	}
}

func TestIsHopscotchChatModelFiltersByEndpointFamily(t *testing.T) {
	tests := []struct {
		name     string
		families []string
		want     bool
	}{
		{name: "chat model", families: []string{"chat_completions"}, want: true},
		{name: "chat and responses", families: []string{"chat_completions", "responses"}, want: true},
		{name: "responses only", families: []string{"responses"}, want: false},
		{name: "embedding model", families: []string{"embeddings"}, want: false},
		{name: "image model", families: []string{"image_generations"}, want: false},
		{name: "missing families", families: nil, want: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := isHopscotchChatModel(tt.families); got != tt.want {
				t.Fatalf("isHopscotchChatModel(%#v) = %t, want %t", tt.families, got, tt.want)
			}
		})
	}
}

func TestHopscotchModelDiscoveryUsesConfiguredAuthentication(t *testing.T) {
	t.Setenv("HOPSCOTCH_API_KEY", "env-token")
	var requests atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests.Add(1)
		if r.Method != http.MethodGet || r.URL.Path != "/custom/v1/models" {
			t.Errorf("request = %s %s, want GET /custom/v1/models", r.Method, r.URL.Path)
		}
		if got := r.Header.Get("Authorization"); got != "Bearer env-token" {
			t.Errorf("Authorization = %q, want Bearer env-token", got)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = fmt.Fprint(w, `{"data":[
			{"id":" z-ai/glm-5.3 ","uniblock":{"endpoint_families":["chat_completions"]}},
			{"id":"google-aistudio/gemini-4-neon","uniblock":{"endpoint_families":["chat_completions","responses"]}},
			{"id":"google-aistudio/gemini-4-neon","uniblock":{"endpoint_families":["chat_completions"]}},
			{"id":"openai-main/text-embedding-3-small","uniblock":{"endpoint_families":["embeddings"]}},
			{"id":"openai-main/responses-only","uniblock":{"endpoint_families":["responses"]}},
			{"id":"  ","uniblock":{"endpoint_families":["chat_completions"]}}
		]}`)
	}))
	defer server.Close()

	cfg := defaultAppConfig()
	cfg.LLM.Enabled = true
	cfg.LLM.Provider = "hopscotch"
	cfg.LLM.Auth = LLMAuthConfig{}
	provider := cfg.LLM.Providers["hopscotch"]
	provider.Endpoint = server.URL + "/custom/v1/"
	provider.Auth = LLMAuthConfig{Mode: llmAuthModeEnv, EnvVar: "HOPSCOTCH_API_KEY"}
	cfg.LLM.Providers["hopscotch"] = provider

	infos, err := fetchAvailableLLMModelInfos(context.Background(), cfg)
	if err != nil {
		t.Fatalf("fetchAvailableLLMModelInfos() error = %v", err)
	}
	var ids []string
	for _, info := range infos {
		ids = append(ids, info.ID)
	}
	if want := []string{"google-aistudio/gemini-4-neon", "z-ai/glm-5.3"}; !slices.Equal(ids, want) {
		t.Errorf("model IDs = %q, want %q", ids, want)
	}
	if got := requests.Load(); got != 1 {
		t.Errorf("requests = %d, want 1", got)
	}
}

func TestHopscotchModelDiscoveryRequiresCredential(t *testing.T) {
	t.Setenv("HOPSCOTCH_API_KEY", "")
	var requests atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests.Add(1)
	}))
	defer server.Close()

	cfg := defaultAppConfig()
	cfg.LLM.Enabled = true
	cfg.LLM.Provider = "hopscotch"
	cfg.LLM.Auth = LLMAuthConfig{}
	provider := cfg.LLM.Providers["hopscotch"]
	provider.Endpoint = server.URL
	provider.Auth = LLMAuthConfig{Mode: llmAuthModeEnv, EnvVar: "HOPSCOTCH_API_KEY"}
	cfg.LLM.Providers["hopscotch"] = provider

	_, err := fetchAvailableLLMModelInfos(context.Background(), cfg)
	if err == nil {
		t.Fatal("fetchAvailableLLMModelInfos() succeeded without a credential")
	}
	if got := requests.Load(); got != 0 {
		t.Errorf("requests = %d, want 0 without a credential", got)
	}
}

func TestTrustedRouterModelDiscoveryListsChatModels(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/v1/models" {
			t.Errorf("request = %s %s, want GET /v1/models", r.Method, r.URL.Path)
		}
		if got := r.Header.Get("Authorization"); got != "Bearer test-token" {
			t.Errorf("Authorization = %q, want Bearer test-token", got)
		}
		if got := r.Header.Get("X-Title"); got != "jobscout" {
			t.Errorf("X-Title = %q, want jobscout", got)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = fmt.Fprint(w, `{"data":[
			{"id":"anthropic/claude-haiku-5.5","architecture":{"output_modalities":["text"]},"trustedrouter":{"supports_chat":true}},
			{"id":"deepseek/deepseek-v4-flash","architecture":{"output_modalities":["text"]},"trustedrouter":{"supports_chat":true}},
			{"id":"baai/bge-m3","architecture":{"output_modalities":["text"]},"trustedrouter":{"supports_chat":false}}
		]}`)
	}))
	defer server.Close()

	cfg := defaultAppConfig()
	cfg.LLM.Enabled = true
	cfg.LLM.Provider = "trustedrouter"
	cfg.LLM.Auth = LLMAuthConfig{}
	provider := cfg.LLM.Providers["trustedrouter"]
	provider.Endpoint = server.URL + "/v1/"
	provider.Auth = LLMAuthConfig{Mode: llmAuthModeLiteral, Value: "test-token"}
	cfg.LLM.Providers["trustedrouter"] = provider

	infos, err := fetchAvailableLLMModelInfos(context.Background(), cfg)
	if err != nil {
		t.Fatalf("fetchAvailableLLMModelInfos() error = %v", err)
	}
	var ids []string
	for _, info := range infos {
		ids = append(ids, info.ID)
	}
	slices.Sort(ids)
	if want := []string{"anthropic/claude-haiku-5.5", "deepseek/deepseek-v4-flash"}; !slices.Equal(ids, want) {
		t.Errorf("model IDs = %q, want %q", ids, want)
	}
}

func TestInitLLMSendsAppTitleOnlyToTrustedRouter(t *testing.T) {
	for provider, want := range map[string]string{"trustedrouter": "jobscout", "openrouter": ""} {
		t.Run(provider, func(t *testing.T) {
			t.Setenv(envVarForProvider(provider), "test-token")
			var requests atomic.Int32
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				requests.Add(1)
				if r.URL.Path != "/v1/chat/completions" {
					t.Errorf("path = %s, want /v1/chat/completions", r.URL.Path)
				}
				if got := r.Header.Get("X-Title"); got != want {
					t.Errorf("X-Title = %q, want %q", got, want)
				}
				w.Header().Set("Content-Type", "application/json")
				_, _ = fmt.Fprint(w, `{"choices":[{"message":{"role":"assistant","content":"OK"},"finish_reason":"stop"}]}`)
			}))
			defer server.Close()

			model, err := initLLM(context.Background(), provider, LLMProviderConfig{Model: "deepseek/deepseek-v4-flash", Endpoint: server.URL + "/v1"})
			if err != nil {
				t.Fatalf("initLLM() error = %v", err)
			}
			if _, err := llms.GenerateFromSinglePrompt(context.Background(), model, "Hi"); err != nil {
				t.Fatalf("GenerateFromSinglePrompt() error = %v", err)
			}
			if got := requests.Load(); got != 1 {
				t.Errorf("requests = %d, want 1", got)
			}
		})
	}
}

func TestInfronModelDiscovery(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/v1/models" || r.Header.Get("Authorization") != "" {
			t.Error("expected a public GET /v1/models without credentials")
		}
		_, _ = fmt.Fprint(w, `{"data":[
			{"id":"z/model","category_type":"LLM","input_modalities":["text","image"],"output_modalities":["text"],"supported_endpoint_types":["openai"]},
			{"id":"a/model","category_type":"LLM","input_modalities":["Image","Text"],"output_modalities":["TEXT"],"supported_endpoint_types":["gemini","openai"]},
			{"id":"speech","category_type":"LLM","input_modalities":["text"],"output_modalities":["Text-to-Speech"],"supported_endpoint_types":["openai"]},
			{"id":" z/model ","category_type":"LLM","input_modalities":["text"],"output_modalities":["text"],"supported_endpoint_types":["openai"]},
			{"id":"image","category_type":"LLM","input_modalities":["text"],"output_modalities":["image"],"supported_endpoint_types":["openai"]},
			{"id":"responses","category_type":"LLM","input_modalities":["text"],"output_modalities":["text"],"supported_endpoint_types":["openai-response"]},
			{"id":"old","category_type":"LLM","input_modalities":["text"],"output_modalities":["text"],"supported_endpoint_types":["openai"],"deprecated":true},
			{"id":"preview","category_type":"LLM","input_modalities":["text"],"output_modalities":["text"],"supported_endpoint_types":["openai"],"is_display_only":true}
		]}`)
	}))
	defer server.Close()
	cfg := defaultAppConfig()
	cfg.LLM.Provider = "infron"
	provider := cfg.LLM.Providers["infron"]
	provider.Endpoint = server.URL + "/v1/"
	cfg.LLM.Providers["infron"] = provider

	models, err := FetchAvailableLLMModels(t.Context(), cfg)
	if err != nil {
		t.Fatal(err)
	}
	if got := models.IDs(); !slices.Equal(got, []string{"z/model", "a/model"}) {
		t.Errorf("unexpected models %v", got)
	}
}

func TestInfronTaskChat(t *testing.T) {
	t.Setenv("INFRON_API_KEY", "fixture")
	t.Setenv("OPENAI_API_KEY", "other")
	t.Setenv("OPENAI_ORGANIZATION", "other")
	t.Setenv("GEMINI_API_KEY", "other")
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/v1/chat/completions" {
			t.Errorf("unexpected path %s %s", r.Method, r.URL.Path)
		}
		if r.Header.Get("Authorization") != "Bearer fixture" || r.Header.Get("OpenAI-Organization") != "" {
			t.Error("expected only the Infron credential")
		}
		var body struct {
			Model string `json:"model"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil || body.Model != "qwen/qwen3.6-plus" {
			t.Errorf("unexpected model %q, error %v", body.Model, err)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = fmt.Fprint(w, `{"choices":[{"message":{"role":"assistant","content":"OK"},"finish_reason":"stop"}]}`)
	}))
	defer server.Close()

	cfg := defaultAppConfig()
	cfg.LLM.Provider = "infron"
	provider := cfg.LLM.Providers["infron"]
	provider.Endpoint = server.URL + "/v1/"
	provider.Models = map[string]string{llmTaskFiltering: "qwen/qwen3.6-plus"}
	cfg.LLM.Providers["infron"] = provider
	model, cleanup, err := InitConfiguredLLMForTask(t.Context(), &cfg, llmTaskFiltering)
	if err != nil {
		t.Fatal(err)
	}
	defer cleanup()
	got, err := llms.GenerateFromSinglePrompt(t.Context(), model, "Hi")
	if err != nil || got != "OK" {
		t.Fatalf("got %q, error %v", got, err)
	}
}

func TestInfronRequiresItsOwnKey(t *testing.T) {
	t.Setenv("INFRON_API_KEY", "")
	t.Setenv("GEMINI_API_KEY", "other")
	t.Setenv("OPENAI_API_KEY", "other")
	cfg := defaultAppConfig()
	cfg.LLM.Provider = "infron"
	_, cleanup, err := InitConfiguredLLM(t.Context(), &cfg)
	if cleanup != nil {
		defer cleanup()
	}
	if err == nil || !strings.Contains(err.Error(), "INFRON_API_KEY") {
		t.Fatalf("expected missing Infron key, got %v", err)
	}
}
