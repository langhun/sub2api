package service

import (
	"errors"
	"net/http"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/Wei-Shaw/sub2api/internal/pkg/claude"
	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
	"github.com/Wei-Shaw/sub2api/internal/util/logredact"
	"github.com/tidwall/gjson"
)

const (
	accountTestBatchKey        = "account_test_batch"
	accountTestBatchAccountKey = "account_test_batch_account"
)

var (
	accountTestHTTPError     = regexp.MustCompile(`(?is)^(.*?(?:returned|status(?: code)?|upstream error)\s+([45]\d\d)|authentication failed\s*\((401)\))\s*:?\s*(.*)$`)
	accountTestAuthHeader    = regexp.MustCompile(`(?i)\b((?:proxy-)?authorization["']?\s*[:=]\s*["']?(?:bearer|basic)\s+)[^"',\s]+`)
	accountTestProxyUserInfo = regexp.MustCompile(`(?i)\b(socks5h?://)[^/\s"'?#]+@`)
)

// IsBatchAccountTestModel keeps automatic probes on text-capable routes, including mapped aliases.
func IsBatchAccountTestModel(account *Account, model string) bool {
	model = strings.ToLower(account.GetMappedModel(model))
	nonText := isCodexDedicatedMediaModel(model) || isOpenAIImageModel(model) ||
		isGrokImageGenerationModel(model) || isGrokVideoGenerationModel(model) ||
		(strings.HasPrefix(model, "gemini-") && strings.Contains(model, "-image")) ||
		strings.Contains(model, "embedding") || strings.Contains(model, "whisper") ||
		strings.Contains(model, "-tts") || strings.Contains(model, "-realtime")
	return !nonText
}

// BatchAccountFallbackModels reuses a native provider's configured models or its probe default.
func BatchAccountFallbackModels(account *Account) []claude.Model {
	if !account.IsMultiProtocolAPIKey() {
		return nil
	}
	ids := account.GetConfiguredAllowedModels()
	if len(ids) == 0 {
		id := account.providerDefaultTestModel()
		if id == "" {
			return nil
		}
		ids = []string{id}
	}
	models := make([]claude.Model, 0, len(ids))
	for _, id := range ids {
		models = append(models, claude.Model{ID: id, Type: "model", DisplayName: id})
	}
	return models
}

// BatchAccountModelError describes a discovery failure independently of the admin HTTP status.
func BatchAccountModelError(account *Account, err error) (code, message string) {
	var upstream *codexModelsManifestUpstreamError
	if errors.As(err, &upstream) && upstream.statusCode != 0 {
		code, message = classifyAccountTestError(upstream.statusCode, upstream.body, err.Error())
	} else {
		code, message = classifyAccountTestError(0, nil, err.Error())
	}
	switch infraerrors.Reason(err) {
	case "OPENAI_CODEX_MODELS_TOKEN_MISSING", "OPENAI_CODEX_MODELS_API_KEY_MISSING":
		code = "invalidAccount"
	}
	message = redactAccountTestDetail(account, message)
	switch code {
	case "invalidAccount", "quotaExhausted", "rateLimited", "permissionDenied", "configuration", "timedOut":
		return code, message
	default:
		return "modelLookupFailed", message
	}
}

func classifyAccountTestError(status int, body []byte, message string) (code, detail string) {
	if prefix := accountTestHTTPError.FindStringSubmatch(message); prefix != nil && status == 0 {
		status, _ = strconv.Atoi(prefix[2] + prefix[3])
		if gjson.Valid(prefix[4]) {
			body = []byte(prefix[4])
		}
	}
	if gjson.ValidBytes(body) {
		if upstreamCode := gjson.GetBytes(body, "error.code").Int(); status == 0 && upstreamCode >= 400 && upstreamCode <= 599 {
			status = int(upstreamCode)
		}
		if reason := extractUpstreamErrorMessage(body); reason != "" {
			message = reason
		} else if reason := gjson.GetBytes(body, "response.error.message").String(); reason != "" {
			message = reason
		} else if status != 0 {
			message = http.StatusText(status)
		}
	}
	return accountTestErrorCategory(status, body, message), message
}

func redactAccountTestDetail(account *Account, message string) string {
	if account != nil {
		for _, key := range []string{"api_key", "access_token", "refresh_token", "id_token", "client_secret", "password"} {
			if value := strings.TrimSpace(account.GetCredential(key)); len(value) >= 4 {
				message = strings.ReplaceAll(message, value, "***")
			}
		}
	}
	// Error text can contain echoed credentials, authorization headers or proxy URLs.
	message = accountTestAuthHeader.ReplaceAllString(message, `${1}***`)
	message = contentModerationBearerPattern.ReplaceAllString(message, `${1}***`)
	message = accountTestProxyUserInfo.ReplaceAllString(message, `${1}***@`)
	detail := redactContentModerationSecrets(message)
	detail = logredact.RedactText(detail, "api_key", "authorization", "token", "secret", "cookie")
	return truncateString(strings.Join(strings.Fields(detail), " "), 400)
}

func accountTestErrorCategory(status int, body []byte, message string) string {
	markers := []string{message, extractUpstreamErrorCode(body)}
	for _, path := range []string{"code", "error.type", "error.status", "response.error.code", "response.error.type", "detail.code", "detail.type"} {
		markers = append(markers, gjson.GetBytes(body, path).String())
	}
	text := strings.ToLower(strings.Join(markers, " "))
	contains := func(values ...string) bool {
		return slices.ContainsFunc(values, func(value string) bool { return strings.Contains(text, value) })
	}
	requestWindowLimit := contains("requests per min", "tokens per min", "requests per second", "tokens per second", "perminute", "persecond")
	switch {
	case strings.TrimSpace(message) == "Account not found":
		return "accountMissing"
	case status == http.StatusPaymentRequired ||
		contains("insufficient_quota", "insufficient_balance", "billing_hard_limit_reached", "usage_limit_reached", "gousagelimiterror", "billing_not_active", "credits exhausted") ||
		!requestWindowLimit && (contains("quota_exceeded", "daily quota", "daily limit") || isOpenAIAccountQuotaExhaustedError(http.StatusTooManyRequests, message, body)):
		return "quotaExhausted"
	case contains("model_not_found", "model_not_available", "unsupported_model", "invalid_model", "model_unavailable", "does not support the requested model", "model is not supported", "模型不存在", "不支持该模型") || isExplicitOpenAIModelAvailabilityMessage(message) ||
		strings.HasPrefix(text, "models/") && contains("is not found", "is not supported"):
		return "modelUnavailable"
	case status == http.StatusUnauthorized || contains("unauthorized", "unauthenticated", "authentication_error", "authentication failed", "invalid_api_key", "invalid api key", "incorrect api key", "invalid_token", "invalid_grant", "token_expired", "token expired", "token has expired", "token has been revoked", "account_deactivated", "account has been deactivated", "api_key_disabled", "no api key", "no openai api key", "no access token", "no codex backend access token", "账号失效", "凭证已过期"):
		return "invalidAccount"
	case status == http.StatusTooManyRequests || requestWindowLimit || contains("rate limit", "rate_limit", "too many requests", "resource_exhausted", "throttl", "请求过于频繁", "限流"):
		return "rateLimited"
	case status == http.StatusForbidden || contains("permission_denied", "permission_error", "permission denied", "forbidden", "权限不足"):
		return "permissionDenied"
	case status == http.StatusRequestTimeout || status == http.StatusGatewayTimeout || contains("timeout", "timed out", "deadline exceeded", "超时"):
		return "timedOut"
	case contains("invalid base url", "base url is configured", "unsupported account type", "invalid openai base url", "invalid openai model list url", "invalid proxy", "credentials", "not configured"):
		return "configuration"
	case status >= 500 || contains("overloaded_error", "server_error", "service_unavailable", "service unavailable", "api_error"):
		return "upstream"
	case status >= 400 || contains("invalid_request_error", "bad request", "invalid_argument", "not_found_error"):
		return "invalidRequest"
	case contains("request failed", "connection refused", "connection reset", "no such host", "network", "dial tcp", "tls:", "proxyconnect", "stream read error"):
		return "network"
	case contains("ended before", "unexpected eof", "invalid chat completions response", "failed to parse response", "failed to read response"):
		return "incompleteStream"
	default:
		return "other"
	}
}
