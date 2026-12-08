//go:build unit

package service

import (
	"bufio"
	"context"
	"errors"
	"net/http"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

func TestGeminiForwardNative_StreamLocalLimitsDoNotFailOver(t *testing.T) {
	gin.SetMode(gin.TestMode)
	for _, tt := range []struct {
		name, body string
		maxLine    int
		transport  bool
	}{
		{"line limit", "data: " + strings.Repeat("x", 64) + "\n\n", 32, true},
		{"event limit", strings.Repeat(": comment\n", 5) + "\n", 32, true},
		{"prelude limit", strings.Repeat(":"+strings.Repeat("x", 4094)+"\n\n", 256), 8192, false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			svc := newGeminiSignalService("text/event-stream", tt.body)
			svc.cfg.Gateway.MaxLineSize = tt.maxLine
			c, rec := newGeminiNativeTestContext(t)
			result, err := svc.ForwardNative(context.Background(), c, geminiSignalTestAccount(),
				"gemini-3.7-flash", "streamGenerateContent", true, geminiSignalTestRequest())

			require.ErrorIs(t, err, bufio.ErrTooLong)
			require.Equal(t, tt.transport, errors.Is(err, errSSETransportLimit))
			var failure *UpstreamFailoverError
			require.NotErrorAs(t, err, &failure)
			require.Nil(t, result)
			require.Equal(t, http.StatusBadGateway, rec.Code)
			require.JSONEq(t, `{"error":{"code":502,"message":"Upstream stream exceeded the response limit","status":"INTERNAL"}}`, rec.Body.String())
			require.Empty(t, upstreamErrorEventsFromContext(t, c))
		})
	}
}
