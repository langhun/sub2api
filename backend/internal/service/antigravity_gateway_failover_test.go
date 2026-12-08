package service

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"errors"
	"io"
	"net"
	"net/http"
	"net/url"
	"strings"
	"testing"
	"testing/iotest"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

func TestAntigravityTransportExhaustionLeavesResponseOpenForNextAccount(t *testing.T) {
	gin.SetMode(gin.TestMode)
	const model = "gemini-3.1-pro-high"

	cases := []struct {
		name, path, body string
		cause            error
		forward          func(*AntigravityGatewayService, *gin.Context, *Account, []byte) (*ForwardResult, error)
	}{
		{
			name: "Claude DNS failure",
			path: "/v1/messages",
			body: `{"model":"claude-sonnet-4-6","max_tokens":32,"messages":[{"role":"user","content":"hi"}]}`,
			cause: &net.OpError{Op: "dial", Net: "tcp",
				Err: &net.DNSError{Err: "no such host", Name: "upstream.example", IsNotFound: true}},
			forward: func(s *AntigravityGatewayService, c *gin.Context, a *Account, b []byte) (*ForwardResult, error) {
				return s.Forward(c.Request.Context(), c, a, b, true)
			},
		},
		{
			name:  "Gemini TLS failure",
			path:  "/v1beta/models/" + model + ":streamGenerateContent",
			body:  `{"contents":[{"role":"user","parts":[{"text":"hi"}]}]}`,
			cause: &tls.CertificateVerificationError{Err: x509.UnknownAuthorityError{}},
			forward: func(s *AntigravityGatewayService, c *gin.Context, a *Account, b []byte) (*ForwardResult, error) {
				return s.ForwardGemini(c.Request.Context(), c, a, model, "streamGenerateContent", true, b, true)
			},
		},
		{
			name:  "Chat Completions proxy rejection",
			path:  "/v1/chat/completions",
			body:  `{"model":"gemini-3.1-pro-high","messages":[{"role":"user","content":"hi"}]}`,
			cause: errors.New("Proxy Authentication Required"),
			forward: func(s *AntigravityGatewayService, c *gin.Context, a *Account, b []byte) (*ForwardResult, error) {
				return s.ForwardAsChatCompletions(c.Request.Context(), c, a, b, nil)
			},
		},
		{
			name:  "Responses upstream connection closes",
			path:  "/v1/responses",
			body:  `{"model":"gemini-3.1-pro-high","input":"hi","stream":true}`,
			cause: io.EOF,
			forward: func(s *AntigravityGatewayService, c *gin.Context, a *Account, b []byte) (*ForwardResult, error) {
				return s.ForwardAsResponses(c.Request.Context(), c, a, b, nil)
			},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			transportErr := &url.Error{Op: "Post", URL: "https://upstream.example", Err: tc.cause}
			upstream := &queuedHTTPUpstreamStub{errors: []error{transportErr, transportErr, transportErr}}
			svc := newAntigravityCompatService(config.GatewayConfig{}, upstream)
			account := newAntigravityCompatAccount(AccountTypeOAuth)
			if tc.path == "/v1/chat/completions" {
				proxyID := int64(10)
				account.ProxyID = &proxyID
				account.Proxy = &Proxy{ID: proxyID, Protocol: "http", Host: "proxy.example", Port: 8080}
			}
			body := []byte(tc.body)
			c, rec := newAntigravityCompatContext(http.MethodPost, tc.path, body)

			result, err := tc.forward(svc, c, account, body)

			require.Nil(t, result)
			var failover *UpstreamFailoverError
			require.ErrorAs(t, err, &failover)
			require.ErrorIs(t, err, transportErr)
			require.Equal(t, http.StatusBadGateway, failover.StatusCode)
			require.True(t, failover.ShouldRetryNextAccount())
			require.False(t, failover.RetryableOnSameAccount)
			require.False(t, failover.ForceCacheBilling)
			require.False(t, c.Writer.Written())
			require.Empty(t, rec.Body.String())
			require.Equal(t, 3, upstream.callCount)
		})
	}
}

func TestAntigravityTransportFailureDoesNotSwitchForLocalErrorOrCanceledRequest(t *testing.T) {
	gin.SetMode(gin.TestMode)
	const body = `{"model":"gemini-3.1-pro-high","messages":[{"role":"user","content":"hi"}]}`

	t.Run("malformed proxy URL", func(t *testing.T) {
		t.Parallel()
		localErr := &url.Error{Op: "parse", URL: "http://bad%", Err: url.EscapeError("%")}
		upstream := &queuedHTTPUpstreamStub{errors: []error{localErr, localErr, localErr}}
		svc := newAntigravityCompatService(config.GatewayConfig{}, upstream)
		c, rec := newAntigravityCompatContext(http.MethodPost, "/v1/chat/completions", []byte(body))

		_, err := svc.ForwardAsChatCompletions(c.Request.Context(), c, newAntigravityCompatAccount(AccountTypeOAuth), []byte(body), nil)

		require.Error(t, err)
		var failover *UpstreamFailoverError
		require.False(t, errors.As(err, &failover))
		require.Equal(t, http.StatusBadGateway, rec.Code)
	})

	t.Run("canceled during the final transport attempt", func(t *testing.T) {
		t.Parallel()
		transportErr := &net.OpError{Op: "dial", Err: io.EOF}
		c, rec := newAntigravityCompatContext(http.MethodPost, "/v1/chat/completions", []byte(body))
		ctx, cancel := context.WithCancel(c.Request.Context())
		defer cancel()
		c.Request = c.Request.WithContext(ctx)
		upstream := &queuedHTTPUpstreamStub{
			errors: []error{transportErr, transportErr, transportErr},
			onCall: func(_ *http.Request, stub *queuedHTTPUpstreamStub) {
				if stub.callCount == 3 {
					cancel()
				}
			},
		}
		svc := newAntigravityCompatService(config.GatewayConfig{}, upstream)

		_, err := svc.ForwardAsChatCompletions(ctx, c, newAntigravityCompatAccount(AccountTypeOAuth), []byte(body), nil)

		require.Error(t, err)
		var failover *UpstreamFailoverError
		require.False(t, errors.As(err, &failover))
		require.Equal(t, antigravityStatusClientClosed, rec.Code)
		require.Equal(t, 3, upstream.callCount)
	})
}

func TestAntigravityNativeStreamReadFailureRespectsFirstOutput(t *testing.T) {
	gin.SetMode(gin.TestMode)
	svc := newAntigravityTestService(&config.Config{Gateway: config.GatewayConfig{StreamDataIntervalTimeout: 1}})
	const data = `data: {"response":{"candidates":[{"content":{"parts":[{"text":"hello"}]}}]}}` + "\n\n"
	for _, tc := range []struct {
		name   string
		handle func(*gin.Context, *http.Response) (*antigravityStreamResult, error)
	}{
		{
			name: "Claude",
			handle: func(c *gin.Context, resp *http.Response) (*antigravityStreamResult, error) {
				return svc.handleClaudeStreamingResponse(c, resp, time.Now(), "claude-sonnet-4-6")
			},
		},
		{
			name: "Gemini",
			handle: func(c *gin.Context, resp *http.Response) (*antigravityStreamResult, error) {
				return svc.handleGeminiStreamingResponse(c, resp, time.Now())
			},
		},
	} {
		t.Run(tc.name+"/before output after a comment", func(t *testing.T) {
			c, rec := newAntigravityCompatContext(http.MethodPost, "/", nil)
			body := io.MultiReader(strings.NewReader(": upstream keepalive\n\n"), iotest.ErrReader(io.ErrUnexpectedEOF))
			resp := &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(body)}

			_, err := tc.handle(c, resp)

			var failover *UpstreamFailoverError
			require.ErrorAs(t, err, &failover)
			require.True(t, failover.ShouldRetryNextAccount())
			require.False(t, c.Writer.Written())
			require.Empty(t, rec.Header().Get("Content-Type"))
			require.Empty(t, rec.Body.String())
		})
		t.Run(tc.name+"/clean EOF after only a comment", func(t *testing.T) {
			c, rec := newAntigravityCompatContext(http.MethodPost, "/", nil)
			resp := &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(": keepalive\n\n"))}

			_, err := tc.handle(c, resp)

			var failover *UpstreamFailoverError
			require.ErrorAs(t, err, &failover)
			require.True(t, failover.RetryableOnSameAccount)
			require.False(t, c.Writer.Written())
			require.Empty(t, rec.Body.String())
		})
		t.Run(tc.name+"/idle before output", func(t *testing.T) {
			c, rec := newAntigravityCompatContext(http.MethodPost, "/", nil)
			reader, writer := io.Pipe()
			defer func() { _ = reader.Close() }()
			defer func() { _ = writer.Close() }()
			resp := &http.Response{StatusCode: http.StatusOK, Body: reader}

			_, err := tc.handle(c, resp)

			var failover *UpstreamFailoverError
			require.ErrorAs(t, err, &failover)
			require.True(t, failover.ShouldRetryNextAccount())
			require.False(t, c.Writer.Written())
			require.Empty(t, rec.Body.String())
		})
		t.Run(tc.name+"/after output", func(t *testing.T) {
			c, rec := newAntigravityCompatContext(http.MethodPost, "/", nil)
			body := io.MultiReader(strings.NewReader(data), iotest.ErrReader(io.ErrUnexpectedEOF))
			resp := &http.Response{
				StatusCode: http.StatusOK,
				Header:     http.Header{"X-Request-Id": {"first-account"}},
				Body:       io.NopCloser(body),
			}

			_, err := tc.handle(c, resp)

			require.ErrorIs(t, err, io.ErrUnexpectedEOF)
			var failover *UpstreamFailoverError
			require.False(t, errors.As(err, &failover))
			require.Contains(t, rec.Body.String(), "hello")
			require.Equal(t, 1, strings.Count(rec.Body.String(), "event: error"))
			require.Equal(t, "first-account", rec.Header().Get("X-Request-Id"))
		})
	}
}
