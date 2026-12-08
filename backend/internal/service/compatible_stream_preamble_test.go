//go:build unit

package service

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/pkg/apicompat"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

func TestCompatibleStreamPreambleBudgetPreservesFrames(t *testing.T) {
	ccStart := `data: {"id":"chat-1","choices":[{"index":0,"delta":{"role":"assistant"}}],"padding":"%s"}` + "\n\n"
	ccOutput := "data: {\"choices\":[{\"index\":0,\"delta\":{\"content\":\"hello\"},\"finish_reason\":\"stop\"}]}\n\n" +
		"data: [DONE]\n\n"
	anthropicStart := "event: message_start\n" +
		`data: {"type":"message_start","message":{"id":"msg-1","content":[],"usage":{"input_tokens":8}},"padding":"%s"}` + "\n\n"
	anthropicOutput := "event: content_block_delta\n" +
		"data: {\"type\":\"content_block_delta\",\"index\":0,\"delta\":{\"type\":\"text_delta\",\"text\":\"hello\"}}\n\n" +
		"event: message_stop\ndata: {\"type\":\"message_stop\"}\n\n"
	padding := strings.Repeat("x", 65*1024)
	for _, backend := range []string{"raw-chat", "converted-chat", "anthropic", "anthropic-passthrough"} {
		for _, budget := range []string{"bytes", "items"} {
			t.Run(backend+"/"+budget, func(t *testing.T) {
				rec := httptest.NewRecorder()
				c, _ := gin.CreateTestContext(rec)
				c.Request = httptest.NewRequest(http.MethodPost, "/v1/messages", nil)
				resp := &http.Response{StatusCode: http.StatusOK, Header: make(http.Header)}
				start, output := ccStart, ccOutput
				if strings.HasPrefix(backend, "anthropic") {
					start, output = anthropicStart, anthropicOutput
				}
				prefix := fmt.Sprintf(start, padding)
				if budget == "items" {
					prefix = strings.Repeat(fmt.Sprintf(start, ""), 65)
				}
				resp.Body = io.NopCloser(strings.NewReader(prefix + output))
				account := &Account{ID: 1}
				switch backend {
				case "raw-chat":
					s := &OpenAIGatewayService{cfg: rawChatCompletionsTestConfig()}
					_, err := s.streamRawChatCompletions(c, resp, account, "model", "model", "model",
						nil, nil, time.Now(), openAISilentRefusalMinRequestBodyBytes)
					require.NoError(t, err)
					require.Equal(t, prefix+output, rec.Body.String())
				case "converted-chat":
					s := &OpenAIGatewayService{cfg: rawChatCompletionsTestConfig()}
					count := 0
					scan := s.scanCCStream(c, resp, account, "model", "test", "", time.Now(),
						func(chunk *apicompat.ChatCompletionsChunk) {
							if chunk.ID == "chat-1" {
								count++
							}
						})
					require.NoError(t, scan.Err)
					want := 1
					if budget == "items" {
						want = 65
					}
					require.Equal(t, want, count)
				case "anthropic":
					s := newMinimalGatewayService()
					_, err := s.handleStreamingResponse(context.Background(), resp, c, account, time.Now(), "model", "model", false)
					require.NoError(t, err)
					require.Contains(t, rec.Body.String(), prefix)
					require.Contains(t, rec.Body.String(), "hello")
				case "anthropic-passthrough":
					s := newMinimalGatewayService()
					_, err := s.handleStreamingResponseAnthropicAPIKeyPassthrough(context.Background(), resp, c, account, time.Now(), "model")
					require.NoError(t, err)
					require.Equal(t, prefix+output, rec.Body.String())
				}
				require.True(t, IsResponseCommitted(c), "staged frames delivered to the client must never be replayed")
			})
		}
	}
}
