package service

import (
	"context"
	"strings"

	"github.com/Wei-Shaw/sub2api/internal/pkg/xai"
)

// openAIMessagesDispatchContextKey marks the OpenAI-compatible Anthropic
// Messages path. The scheduler uses it to resolve the dispatch model from the
// group selected for this request, rather than leaking the primary group's
// mapping into a smart-routed candidate.
type openAIMessagesDispatchContextKey struct{}

// WithOpenAIMessagesDispatch marks ctx as an Anthropic Messages dispatch
// request. It is intentionally explicit so normal Chat/Responses requests do
// not inherit Messages-specific group model aliases.
func WithOpenAIMessagesDispatch(ctx context.Context, enabled bool) context.Context {
	if !enabled {
		return ctx
	}
	return context.WithValue(ctx, openAIMessagesDispatchContextKey{}, true)
}

func isOpenAIMessagesDispatch(ctx context.Context) bool {
	enabled, _ := ctx.Value(openAIMessagesDispatchContextKey{}).(bool)
	return enabled
}

func (s *OpenAIGatewayService) selectedMessagesDispatchModel(ctx context.Context, requestedModel string) string {
	normalizedModel := NormalizeOpenAICompatRequestedModel(requestedModel)
	if !isOpenAIMessagesDispatch(ctx) {
		return normalizedModel
	}
	apiKey, ok := APIKeyFromContext(ctx)
	if !ok || apiKey == nil || apiKey.Group == nil {
		return normalizedModel
	}
	if mapped := strings.TrimSpace(apiKey.Group.ResolveMessagesDispatchModel(normalizedModel)); mapped != "" {
		return mapped
	}
	mapping, _ := s.ResolveChannelMappingAndRestrict(ctx, apiKey.GroupID, requestedModel)
	if mapping.Mapped && strings.TrimSpace(mapping.MappedModel) != "" {
		return NormalizeOpenAICompatRequestedModel(mapping.MappedModel)
	}
	return normalizedModel
}

const (
	defaultOpenAIMessagesDispatchOpusMappedModel   = "gpt-5.4"
	defaultOpenAIMessagesDispatchSonnetMappedModel = "gpt-5.3-codex"
	defaultOpenAIMessagesDispatchHaikuMappedModel  = "gpt-5.4-mini"
)

func normalizeOpenAIMessagesDispatchMappedModel(model string) string {
	model = NormalizeOpenAICompatRequestedModel(strings.TrimSpace(model))
	model = strings.TrimSpace(model)
	if !isOpenAIMessagesDispatchTarget(model) {
		return ""
	}
	return model
}

// isOpenAIMessagesDispatchTarget rejects model families that belong to a
// different upstream protocol. Messages dispatch runs on an OpenAI group, so
// accepting a gemini-* or claude-* target would make a model alias look like a
// cross-platform route even though the account stayed OpenAI. Custom OpenAI-
// compatible providers may use their own model names, so only known foreign
// families are denied here rather than imposing a gpt-* allowlist.
func isOpenAIMessagesDispatchTarget(model string) bool {
	return strings.TrimSpace(model) != "" && knownForeignModelFamilyForModel(model) == ""
}

func normalizeOpenAIMessagesDispatchModelConfig(cfg OpenAIMessagesDispatchModelConfig) OpenAIMessagesDispatchModelConfig {
	out := OpenAIMessagesDispatchModelConfig{
		OpusMappedModel:   normalizeOpenAIMessagesDispatchMappedModel(cfg.OpusMappedModel),
		SonnetMappedModel: normalizeOpenAIMessagesDispatchMappedModel(cfg.SonnetMappedModel),
		HaikuMappedModel:  normalizeOpenAIMessagesDispatchMappedModel(cfg.HaikuMappedModel),
	}

	if len(cfg.ExactModelMappings) > 0 {
		out.ExactModelMappings = make(map[string]string, len(cfg.ExactModelMappings))
		for requestedModel, mappedModel := range cfg.ExactModelMappings {
			requestedModel = strings.TrimSpace(requestedModel)
			mappedModel = normalizeOpenAIMessagesDispatchMappedModel(mappedModel)
			if requestedModel == "" || mappedModel == "" {
				continue
			}
			out.ExactModelMappings[requestedModel] = mappedModel
		}
		if len(out.ExactModelMappings) == 0 {
			out.ExactModelMappings = nil
		}
	}

	return out
}

func claudeMessagesDispatchFamily(model string) string {
	normalized := strings.ToLower(strings.TrimSpace(model))
	if !strings.HasPrefix(normalized, "claude") {
		return ""
	}
	switch {
	case strings.Contains(normalized, "opus"):
		return "opus"
	case strings.Contains(normalized, "sonnet"):
		return "sonnet"
	case strings.Contains(normalized, "haiku"):
		return "haiku"
	default:
		return ""
	}
}

func (g *Group) ResolveMessagesDispatchModel(requestedModel string) string {
	if g == nil {
		return ""
	}
	requestedModel = strings.TrimSpace(requestedModel)
	if requestedModel == "" {
		return ""
	}

	if g.Platform == PlatformGrok {
		if claudeMessagesDispatchFamily(requestedModel) == "" {
			return ""
		}
		opts := xai.RuntimeModelMappingOptions()
		if !opts.EnableCrossClientMap {
			return ""
		}
		return xai.ModelMappingWithOptions(opts)["claude-*"]
	}

	// 国产供应商 / OpenCode 分组:调度级模型映射不适用(其配置被 sanitize 置空,
	// 且下方的 gpt-5.x 默认值是 openai 专属,发给这些上游必错)。模型改写完全
	// 交给账号级 model_mapping;Anthropic 协议上游本身接受 claude-* 模型名。
	if IsMultiProtocolAPIKeyProvider(g.Platform) {
		return ""
	}

	cfg := normalizeOpenAIMessagesDispatchModelConfig(g.MessagesDispatchModelConfig)
	if mappedModel := strings.TrimSpace(cfg.ExactModelMappings[requestedModel]); mappedModel != "" {
		return mappedModel
	}

	switch claudeMessagesDispatchFamily(requestedModel) {
	case "opus":
		if mappedModel := strings.TrimSpace(cfg.OpusMappedModel); mappedModel != "" {
			return mappedModel
		}
		return defaultOpenAIMessagesDispatchOpusMappedModel
	case "sonnet":
		if mappedModel := strings.TrimSpace(cfg.SonnetMappedModel); mappedModel != "" {
			return mappedModel
		}
		return defaultOpenAIMessagesDispatchSonnetMappedModel
	case "haiku":
		if mappedModel := strings.TrimSpace(cfg.HaikuMappedModel); mappedModel != "" {
			return mappedModel
		}
		return defaultOpenAIMessagesDispatchHaikuMappedModel
	default:
		return ""
	}
}

func sanitizeGroupMessagesDispatchFields(g *Group) {
	if g == nil || g.Platform == PlatformOpenAI {
		return
	}
	if g.Platform != PlatformComposite {
		g.AllowMessagesDispatch = false
	}
	g.DefaultMappedModel = ""
	g.MessagesDispatchModelConfig = OpenAIMessagesDispatchModelConfig{}
}
