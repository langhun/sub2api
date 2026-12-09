//go:build unit

package routes

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/stretchr/testify/require"
)

func TestDeepSeekGatewaySwitchesUpstreamsBeforeOutput(t *testing.T) {
	const (
		first      = int64(4911)
		second     = int64(4912)
		opaque     = `{"error":{"type":"invalid_request_error","message":"Invalid request parameters."}}`
		field      = `{"error":{"type":"invalid_request_error","param":"temperature","message":"Invalid request parameters."}}`
		chat       = `{"model":"deepseek-flash","messages":[{"role":"user","content":"hi"}]}`
		msg        = `{"model":"deepseek-flash","messages":[{"role":"user","content":"hi"}],"max_tokens":128}`
		resp       = `{"model":"deepseek-flash","input":"hi"}`
		stream     = `{"model":"deepseek-flash","messages":[{"role":"user","content":"hi"}],"stream":true}`
		role       = `data: {"choices":[{"index":0,"delta":{"role":"assistant"}}]}` + "\n\n"
		text       = `data: {"choices":[{"index":0,"delta":{"content":"first text"}}]}` + "\n\n"
		good       = `data: {"choices":[{"index":0,"delta":{"content":"second text"},"finish_reason":"stop"}]}` + "\n\n" + "data: [DONE]\n\n"
		msgStream  = `{"model":"deepseek-flash","messages":[{"role":"user","content":"hi"}],"max_tokens":128,"stream":true}`
		respStream = `{"model":"deepseek-flash","input":"hi","stream":true}`
		inBand     = "event: error\n" + `data: {"type":"error","error":{"type":"invalid_request_error","message":"Invalid request parameters."}}` + "\n\n"
		badField   = "event: error\n" + `data: {"type":"error","error":{"type":"invalid_request_error","param":"temperature","message":"Invalid temperature; please retry with a valid value."}}` + "\n\n"
		busy       = "event: error\n" + `data: {"type":"error","error":{"type":"overloaded_error","message":"Overloaded"}}` + "\n\n"
		msgStart   = "event: message_start\n" + `data: {"type":"message_start","message":{"id":"msg_relay","type":"message","role":"assistant","model":"deepseek-chat","content":[],"usage":{"input_tokens":1,"output_tokens":0}}}` + "\n\n"
		blockStart = "event: content_block_start\n" + `data: {"type":"content_block_start","index":0,"content_block":{"type":"text","text":""}}` + "\n\n"
		msgGood    = msgStart + blockStart +
			"event: content_block_delta\n" + `data: {"type":"content_block_delta","index":0,"delta":{"type":"text_delta","text":"second text"}}` + "\n\n" +
			"event: content_block_stop\n" + `data: {"type":"content_block_stop","index":0}` + "\n\n" +
			"event: message_delta\n" + `data: {"type":"message_delta","delta":{"stop_reason":"end_turn"},"usage":{"output_tokens":1}}` + "\n\n" +
			"event: message_stop\n" + `data: {"type":"message_stop"}` + "\n\n"
		respStart = "event: response.created\n" + `data: {"type":"response.created","response":{"id":"resp_relay","object":"response","status":"in_progress","model":"deepseek-chat","output":[]}}` + "\n\n"
		respGood  = respStart +
			"event: response.output_text.delta\n" + `data: {"type":"response.output_text.delta","delta":"second text"}` + "\n\n" +
			"event: response.completed\n" + `data: {"type":"response.completed","response":{"id":"resp_relay","object":"response","status":"completed","model":"deepseek-chat","output":[{"type":"message","role":"assistant","content":[{"type":"output_text","text":"second text"}]}],"usage":{"input_tokens":1,"output_tokens":1}}}` + "\n\n"
	)
	for _, tc := range []struct {
		name, path, request, failure     string
		groupPlatform, protocol, success string
		status, wantStatus               int
		wantSecond, repeat, mixed        bool
		allFail, stall                   bool
	}{
		{name: "chat and sticky retry", path: "/v1/chat/completions", request: chat, failure: opaque, status: 400, wantStatus: 200, wantSecond: true, repeat: true},
		{name: "messages bridge", path: "/v1/messages", request: msg, failure: opaque, status: 400, wantStatus: 200, wantSecond: true},
		{name: "responses bridge", path: "/v1/responses", request: resp, failure: opaque, status: 400, wantStatus: 200, wantSecond: true},
		{name: "native responses", path: "/v1/responses", request: resp, failure: opaque, protocol: "responses", status: 400, wantStatus: 200, wantSecond: true},
		{name: "composite pool", path: "/v1/chat/completions", request: chat, failure: opaque, groupPlatform: service.PlatformComposite, status: 400, wantStatus: 200, wantSecond: true},
		{name: "mixed pool chat via messages", path: "/v1/chat/completions", request: stream, failure: msgStart + inBand, groupPlatform: service.PlatformComposite, protocol: "anthropic", success: msgGood, status: 200, wantStatus: 200, wantSecond: true, mixed: true},
		{name: "mixed pool chat via overloaded messages", path: "/v1/chat/completions", request: stream, failure: msgStart + busy, groupPlatform: service.PlatformComposite, protocol: "anthropic", success: msgGood, status: 200, wantStatus: 200, wantSecond: true, mixed: true},
		{name: "mixed pool messages", path: "/v1/messages", request: msgStream, failure: opaque, groupPlatform: service.PlatformComposite, protocol: "anthropic", success: msgGood, status: 400, wantStatus: 200, wantSecond: true, mixed: true},
		{name: "mixed pool responses via messages", path: "/v1/responses", request: respStream, failure: opaque, groupPlatform: service.PlatformComposite, protocol: "anthropic", success: msgGood, status: 400, wantStatus: 200, wantSecond: true, mixed: true},
		{name: "field validation", path: "/v1/chat/completions", request: chat, failure: field, status: 400, wantStatus: 400},
		{name: "context limit", path: "/v1/chat/completions", request: chat, failure: `{"error":{"type":"invalid_request_error","code":"context_length_exceeded","message":"Context length exceeded"}}`, status: 400, wantStatus: 400},
		{name: "authentication", path: "/v1/chat/completions", request: chat, failure: `{"error":{"type":"authentication_error","message":"Invalid API key"}}`, status: 401, wantStatus: 200, wantSecond: true},
		{name: "balance", path: "/v1/messages", request: msg, failure: `{"error":{"type":"insufficient_quota","message":"Insufficient balance"}}`, status: 402, wantStatus: 200, wantSecond: true},
		{name: "model unavailable", path: "/v1/responses", request: resp, failure: `{"error":{"code":"model_not_found","message":"Requested model is not available"}}`, status: 404, wantStatus: 200, wantSecond: true},
		{name: "request timeout", path: "/v1/chat/completions", request: chat, failure: `{"error":{"message":"Request timed out"}}`, status: 408, wantStatus: 200, wantSecond: true},
		{name: "rate limited", path: "/v1/messages", request: msg, failure: `{"error":{"type":"rate_limit_error","message":"Rate limited"}}`, status: 429, wantStatus: 200, wantSecond: true},
		{name: "upstream unavailable", path: "/v1/responses", request: resp, failure: `{"error":{"type":"server_error","message":"Unavailable"}}`, status: 503, wantStatus: 200, wantSecond: true},
		{name: "pool exhausted", path: "/v1/chat/completions", request: chat, failure: opaque, status: 400, wantStatus: 400, wantSecond: true, allFail: true},
		{name: "stream preamble", path: "/v1/chat/completions", request: stream, failure: role + "data: " + opaque + "\n\n", status: 200, wantStatus: 200, wantSecond: true},
		{name: "stream chat validation", path: "/v1/chat/completions", request: stream, failure: role + badField, status: 200, wantStatus: 200},
		{name: "stream messages via responses validation", path: "/v1/messages", request: msgStream, failure: respStart + badField, status: 200, wantStatus: 200, protocol: "responses"},
		{name: "stream native responses validation", path: "/v1/responses", request: respStream, failure: respStart + badField, status: 200, wantStatus: 200, protocol: "responses"},
		{name: "stream overloaded", path: "/v1/chat/completions", request: stream, failure: role + busy, status: 200, wantStatus: 200, wantSecond: true},
		{name: "stream after text", path: "/v1/chat/completions", request: stream, failure: role + text + "data: " + opaque + "\n\n", status: 200, wantStatus: 200},
		{name: "stream empty after role", path: "/v1/chat/completions", request: stream, failure: role, status: 200, wantStatus: 200, wantSecond: true},
		{name: "stream stalls after role", path: "/v1/chat/completions", request: stream, failure: role, status: 200, wantStatus: 200, wantSecond: true, repeat: true, stall: true},
		{name: "stream messages bridge", path: "/v1/messages", request: msgStream, failure: role + inBand, status: 200, wantStatus: 200, wantSecond: true},
		{name: "stream messages bridge stalls after role", path: "/v1/messages", request: msgStream, failure: role, status: 200, wantStatus: 200, wantSecond: true, stall: true},
		{name: "stream messages bridge after text", path: "/v1/messages", request: msgStream, failure: role + text + inBand, status: 200, wantStatus: 200},
		{name: "stream responses bridge", path: "/v1/responses", request: respStream, failure: role + inBand, status: 200, wantStatus: 200, wantSecond: true},
		{name: "stream responses bridge stalls after role", path: "/v1/responses", request: respStream, failure: role, status: 200, wantStatus: 200, wantSecond: true, stall: true},
		{name: "stream responses bridge after text", path: "/v1/responses", request: respStream, failure: role + text, status: 200, wantStatus: 200},
		{name: "stream native responses", path: "/v1/responses", request: respStream, failure: respStart + inBand, status: 200, wantStatus: 200, wantSecond: true, protocol: "responses", success: respGood},
		{name: "stream chat via responses", path: "/v1/chat/completions", request: stream, failure: respStart + inBand, status: 200, wantStatus: 200, wantSecond: true, protocol: "responses", success: respGood},
		{name: "stream messages via responses", path: "/v1/messages", request: msgStream, failure: respStart + inBand, status: 200, wantStatus: 200, wantSecond: true, protocol: "responses", success: respGood},
		{name: "stream native messages", path: "/v1/messages", request: msgStream, failure: msgStart + inBand, status: 200, wantStatus: 200, wantSecond: true, protocol: "anthropic", success: msgGood},
		{name: "stream native messages empty block", path: "/v1/messages", request: msgStream, failure: msgStart + blockStart + inBand, status: 200, wantStatus: 200, wantSecond: true, protocol: "anthropic", success: msgGood},
		{name: "stream native messages validation", path: "/v1/messages", request: msgStream, failure: msgStart + badField, status: 200, wantStatus: 400, protocol: "anthropic"},
		{name: "stream native messages truncated", path: "/v1/messages", request: msgStream, failure: msgStart, status: 200, wantStatus: 200, wantSecond: true, protocol: "anthropic", success: msgGood},
		{name: "stream chat via messages", path: "/v1/chat/completions", request: stream, failure: msgStart + inBand, status: 200, wantStatus: 200, wantSecond: true, protocol: "anthropic", success: msgGood},
		{name: "stream chat via messages empty block", path: "/v1/chat/completions", request: stream, failure: msgStart + blockStart + inBand, status: 200, wantStatus: 200, wantSecond: true, protocol: "anthropic", success: msgGood},
		{name: "stream chat via empty messages", path: "/v1/chat/completions", request: stream, status: 200, wantStatus: 200, wantSecond: true, protocol: "anthropic", success: msgGood},
		{name: "stream chat via messages unnamed error", path: "/v1/chat/completions", request: stream, failure: msgStart + `data: {"error":{"message":"Upstream temporarily unavailable, please retry."}}` + "\n\n", status: 200, wantStatus: 200, wantSecond: true, protocol: "anthropic", success: msgGood},
		{name: "stream responses via messages", path: "/v1/responses", request: respStream, failure: msgStart + inBand, status: 200, wantStatus: 200, wantSecond: true, protocol: "anthropic", success: msgGood},
		{name: "stream responses via messages empty block", path: "/v1/responses", request: respStream, failure: msgStart + blockStart + inBand, status: 200, wantStatus: 200, wantSecond: true, protocol: "anthropic", success: msgGood},
		{name: "stream responses via empty messages", path: "/v1/responses", request: respStream, status: 200, wantStatus: 200, wantSecond: true, protocol: "anthropic", success: msgGood},
		{name: "stream responses via messages truncated", path: "/v1/responses", request: respStream, failure: msgStart, status: 200, wantStatus: 200, wantSecond: true, protocol: "anthropic", success: msgGood},
		{name: "buffered chat via messages", path: "/v1/chat/completions", request: chat, failure: msgStart + inBand, status: 200, wantStatus: 200, wantSecond: true, protocol: "anthropic", success: msgGood},
		{name: "buffered chat via messages truncated", path: "/v1/chat/completions", request: chat, failure: msgStart, status: 200, wantStatus: 200, wantSecond: true, protocol: "anthropic", success: msgGood},
		{name: "buffered responses via messages", path: "/v1/responses", request: resp, failure: msgStart + inBand, status: 200, wantStatus: 200, wantSecond: true, protocol: "anthropic", success: msgGood},
		{name: "buffered responses via messages truncated", path: "/v1/responses", request: resp, failure: msgStart, status: 200, wantStatus: 200, wantSecond: true, protocol: "anthropic", success: msgGood},
	} {
		t.Run(tc.name, func(t *testing.T) {
			group := newPoolPolicyGroup(func(g *service.Group) {
				g.Platform = service.PlatformDeepseek
				if tc.groupPlatform != "" {
					g.Platform = tc.groupPlatform
				}
			})
			a := newPoolPolicyAccount(first, service.PlatformDeepseek, 1)
			b := newPoolPolicyAccount(second, service.PlatformDeepseek, 2)
			a.Credentials["base_url"] = "https://deepseek-first.test"
			b.Credentials["base_url"] = "https://deepseek-second.test"
			a.Credentials["api_protocol"] = tc.protocol
			b.Credentials["api_protocol"] = tc.protocol
			upstream := &captureUpstream{response: func(_ *http.Request, id int64) *http.Response {
				if id == first || tc.allFail {
					contentType := "application/json"
					if tc.status == http.StatusOK {
						contentType = "text/event-stream"
					}
					r := compositeDispatchResponse(contentType, tc.failure)
					r.StatusCode = tc.status
					if tc.stall {
						reader, writer := io.Pipe()
						r.Body = reader
						go func() { _, _ = io.WriteString(writer, tc.failure) }()
						t.Cleanup(func() { _ = writer.Close(); _ = reader.Close() })
					}
					return r
				}
				if tc.success != "" {
					return compositeDispatchResponse("text/event-stream", tc.success)
				}
				if tc.status == http.StatusOK {
					return compositeDispatchResponse("text/event-stream", good)
				}
				return nil
			}}
			accounts := []service.Account{a, b}
			if tc.mixed {
				accounts = append(accounts, newPoolPolicyAccountWithMapping(4913, service.PlatformAnthropic, 90, map[string]any{"deepseek-flash": "claude-sonnet-4-5"}))
			}
			firstOutputTimeout := 0
			if tc.stall {
				firstOutputTimeout = 1
			}
			router, _ := newCompositePoolPolicyTestRouter(t, poolPolicyRouterInput{
				group: group, accounts: accounts, upstream: upstream, streamFirstOutputTimeout: firstOutputTimeout,
			})
			send := func() *httptest.ResponseRecorder {
				req := httptest.NewRequest(http.MethodPost, tc.path, strings.NewReader(tc.request))
				req.Header.Set("Content-Type", "application/json")
				req.Header.Set("session_id", "deepseek-failover-test")
				w := httptest.NewRecorder()
				router.ServeHTTP(w, req)
				require.Equal(t, tc.wantStatus, w.Code, w.Body.String())
				return w
			}
			w := send()
			wantIDs := []int64{first}
			if tc.wantSecond {
				wantIDs = append(wantIDs, second)
				if !tc.allFail {
					require.NotContains(t, w.Body.String(), "Invalid request parameters")
					if tc.status == http.StatusOK || tc.success != "" {
						require.Contains(t, w.Body.String(), "second text")
					} else {
						require.Contains(t, w.Body.String(), `"ok"`)
					}
				}
			}
			if strings.HasSuffix(tc.name, "after text") {
				require.Contains(t, w.Body.String(), "first text")
				require.NotContains(t, w.Body.String(), "second text")
				switch tc.path {
				case "/v1/chat/completions":
					require.Contains(t, w.Body.String(), "Invalid request parameters")
					require.NotContains(t, w.Body.String(), "upstream_stream_truncated", "the upstream already sent a terminal error")
				case "/v1/messages":
					require.Contains(t, w.Body.String(), "event: error")
					require.NotContains(t, w.Body.String(), "event: message_stop")
				case "/v1/responses":
					require.Contains(t, w.Body.String(), "event: response.failed")
					require.NotContains(t, w.Body.String(), "event: response.completed")
				}
			}
			if strings.HasSuffix(tc.name, "validation") && tc.status == 200 {
				require.Contains(t, w.Body.String(), "Invalid temperature")
			}
			if tc.repeat {
				send()
				wantIDs = append(wantIDs, second)
			}
			if tc.stall {
				if tc.path == "/v1/responses" {
					require.Equal(t, 1, strings.Count(w.Body.String(), "event: response.output_text.delta"), w.Body.String())
				} else {
					require.Equal(t, 1, strings.Count(w.Body.String(), "second text"), w.Body.String())
				}
				require.NotContains(t, w.Body.String(), "first_output_timeout")
			}
			var ids []int64
			for _, req := range upstream.capturedSnapshot() {
				ids = append(ids, req.accountID)
			}
			require.Equal(t, wantIDs, ids)
		})
	}
}
