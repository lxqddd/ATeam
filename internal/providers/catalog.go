package providers

import (
	"strings"
	"unicode"
)

type Preset struct {
	Key         string
	Name        string
	Kind        string
	ProviderKey string
	BaseURL     string
	APIType     string
	EnvVar      string
	Compat      map[string]any
	KeyOptional bool
}

var presets = []Preset{
	{
		Key: "deepseek", Name: "DeepSeek", Kind: "preset", ProviderKey: "deepseek",
		BaseURL: "https://api.deepseek.com", APIType: "openai-completions",
		EnvVar: "DEEPSEEK_API_KEY",
	},
	{
		Key: "opencode-go", Name: "OpenCode Go", Kind: "preset", ProviderKey: "opencode-go",
		EnvVar: "OPENCODE_API_KEY",
	},
	{
		Key: "openai", Name: "OpenAI", Kind: "preset", ProviderKey: "openai",
		BaseURL: "https://api.openai.com/v1", APIType: "openai-completions",
		EnvVar: "OPENAI_API_KEY",
	},
	{
		Key: "anthropic", Name: "Anthropic", Kind: "preset", ProviderKey: "anthropic",
		BaseURL: "https://api.anthropic.com", APIType: "anthropic-messages",
		EnvVar: "ANTHROPIC_API_KEY",
	},
	{
		Key: "google", Name: "Google", Kind: "preset", ProviderKey: "google",
		BaseURL: "https://generativelanguage.googleapis.com", APIType: "google-generative-ai",
		EnvVar: "GEMINI_API_KEY",
	},
	{
		Key: "bailian", Name: "百炼（DashScope）", Kind: "custom", ProviderKey: "bailian",
		BaseURL: "https://dashscope.aliyuncs.com/compatible-mode/v1",
		APIType: "openai-completions", Compat: map[string]any{"thinkingFormat": "qwen"},
	},
	{
		Key: "volcano", Name: "火山方舟", Kind: "custom", ProviderKey: "volcano",
		BaseURL: "https://ark.cn-beijing.volces.com/api/v3",
		APIType: "openai-completions",
	},
	{
		Key: "ollama", Name: "Ollama", Kind: "custom", ProviderKey: "ollama",
		BaseURL: "http://localhost:11434/v1", APIType: "openai-completions",
		KeyOptional: true,
	},
	{
		Key: "custom", Name: "自定义", Kind: "custom", ProviderKey: "",
		APIType: "openai-completions",
	},
}

func ListPresets() []Preset {
	out := make([]Preset, len(presets))
	copy(out, presets)
	return out
}

func GetPreset(key string) (Preset, bool) {
	for _, preset := range presets {
		if preset.Key == key {
			return preset, true
		}
	}
	return Preset{}, false
}

func EnvVarFor(providerKey string) string {
	key := SanitizeKey(providerKey)
	if key == "" {
		return ""
	}
	return "ATEAM_PROVIDER_" + strings.ToUpper(strings.ReplaceAll(key, "-", "_")) + "_KEY"
}

func SanitizeKey(value string) string {
	var builder strings.Builder
	lastDash := false
	for _, r := range strings.ToLower(strings.TrimSpace(value)) {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			builder.WriteRune(r)
			lastDash = false
			continue
		}
		if !lastDash && builder.Len() > 0 {
			builder.WriteByte('-')
			lastDash = true
		}
	}
	return strings.Trim(builder.String(), "-")
}
