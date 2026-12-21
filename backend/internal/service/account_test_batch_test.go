package service

import (
	"net/http"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestBatchAccountConnectionErrorsAreClassifiedAndRedacted(t *testing.T) {
	for _, tc := range []struct {
		name   string
		status int
		body   string
		code   string
	}{
		{"expired credential", 401, `{"error":{"code":"invalid_api_key","message":"Key ts-secret is invalid"}}`, "invalidAccount"},
		{"temporary limit", 429, `{"error":{"code":"rate_limit_exceeded","message":"Rate limit exceeded"}}`, "rateLimited"},
		{"minute quota", 429, `{"error":{"status":"RESOURCE_EXHAUSTED","message":"Quota exceeded for GenerateRequestsPerMinutePerProjectPerModel"}}`, "rateLimited"},
		{"billing limit", 429, `{"error":{"code":"insufficient_quota","message":"Out of credits"}}`, "quotaExhausted"},
		{"subscription limit", 429, `{"error":{"type":"usage_limit_reached","message":"Usage limit reached"}}`, "quotaExhausted"},
		{"model access", 403, `{"error":{"code":"model_not_found","message":"This model is unavailable"}}`, "modelUnavailable"},
		{"Gemini model unavailable", 404, `{"error":{"status":"NOT_FOUND","message":"models/gemini-flash is not found for API version v1"}}`, "modelUnavailable"},
		{"forbidden", 403, `{"error":{"code":"permission_denied","message":"Access denied"}}`, "permissionDenied"},
		{"upstream down", 503, `{"message":"Server is restarting"}`, "upstream"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			svc, _, _, c, rec := newTypeSafeAccountTestFixture(t, tc.status, tc.body)
			require.Error(t, svc.TestAccountConnection(c, 31, "test-model", "", "", AccountTestOptions{Batch: true}))
			require.Contains(t, rec.Body.String(), `"code":"`+tc.code+`"`)
			require.Contains(t, rec.Body.String(), `"model":"test-model"`)
			require.NotContains(t, rec.Body.String(), "ts-secret")
			if tc.status == http.StatusUnauthorized {
				require.Contains(t, rec.Body.String(), "Key *** is invalid")
			}
		})
	}
}

func TestBatchAccountStreamUsesErrorCodeAndRedactsUnknownDetails(t *testing.T) {
	svc, _, _, c, rec := newTypeSafeAccountTestFixture(t, http.StatusOK, "")
	c.Set(accountTestBatchKey, true)
	rawEvent := `data: {"type":"response.failed","response":{"error":{"code":"unexpected","message":"Unexpected reply at https://alice:secret@example.test/?token=hidden-token Authorization: Bearer hidden-bearer-token, and socks5://alice:secret@proxy.test Proxy-Authorization: Basic dXNlcjpwYXNz"}}}`
	require.Error(t, svc.processOpenAIStream(c, strings.NewReader(rawEvent+"\n\n")))
	output := rec.Body.String()
	require.Contains(t, output, `"code":"other"`)
	require.Contains(t, output, `Unexpected reply`)
	for _, secret := range []string{"alice:secret", "hidden-token", "hidden-bearer-token", "dXNlcjpwYXNz"} {
		require.NotContains(t, output, secret)
	}

	_, _, _, incomplete, incompleteRec := newTypeSafeAccountTestFixture(t, http.StatusOK, "")
	incomplete.Set(accountTestBatchKey, true)
	require.Error(t, svc.processGeminiStream(incomplete, strings.NewReader("")))
	require.Contains(t, incompleteRec.Body.String(), `"code":"incompleteStream"`)
}

func TestBatchAccountRejectsMappedMediaBeforeSendingRequest(t *testing.T) {
	svc, repo, requests, c, rec := newTypeSafeAccountTestFixture(t, http.StatusOK, "")
	repo.account.Credentials["model_mapping"] = map[string]any{"custom-image-alias": "gpt-image-2"}
	require.Error(t, svc.TestAccountConnection(c, 31, "custom-image-alias", "", "", AccountTestOptions{Batch: true}))
	require.Empty(t, *requests)
	require.Contains(t, rec.Body.String(), `"code":"noTestModel"`)
}
