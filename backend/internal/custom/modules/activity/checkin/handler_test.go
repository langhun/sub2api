package checkin

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/Wei-Shaw/sub2api/internal/custom/modules/activity/contract"
	ippkg "github.com/Wei-Shaw/sub2api/internal/pkg/ip"
	"github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

type handlerServiceStub struct {
	checkinUserID int64
	luckUserID    int64
	luckBet       float64
	luckUseMax    bool
}

type handlerProtectorStub struct {
	userID   int64
	remoteIP string
	proof    CaptchaProof
	err      error
}

func (s *handlerProtectorStub) Verify(_ context.Context, userID int64, remoteIP string, proof CaptchaProof) error {
	s.userID = userID
	s.remoteIP = remoteIP
	s.proof = proof
	return s.err
}

func (s *handlerServiceStub) Checkin(_ context.Context, userID int64) (*contract.CheckinResult, error) {
	s.checkinUserID = userID
	return &contract.CheckinResult{RewardAmount: 2.5}, nil
}

func (s *handlerServiceStub) LuckCheckin(_ context.Context, userID int64, betAmount float64, useMaxBalance bool) (*contract.CheckinResult, error) {
	s.luckUserID = userID
	s.luckBet = betAmount
	s.luckUseMax = useMaxBalance
	return &contract.CheckinResult{RewardAmount: 3.5, BetAmount: betAmount}, nil
}

func (s *handlerServiceStub) GetStatus(context.Context, int64) (*contract.CheckinStatus, error) {
	return &contract.CheckinStatus{CanCheckin: true}, nil
}

func (s *handlerServiceStub) GetCalendar(context.Context, int64) (*contract.CheckinCalendar, error) {
	return &contract.CheckinCalendar{}, nil
}

func TestHandlerCheckinRejectsMissingIdentity(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	handler := NewHandler(&handlerServiceStub{}, nil)
	router.POST("/checkin", handler.Checkin)

	request := httptest.NewRequest(http.MethodPost, "/checkin", nil)
	writer := httptest.NewRecorder()
	router.ServeHTTP(writer, request)

	require.Equal(t, http.StatusUnauthorized, writer.Code)
}

func TestHandlerCheckinVerifiesProtectionBeforeReward(t *testing.T) {
	gin.SetMode(gin.TestMode)
	serviceStub := &handlerServiceStub{}
	protectorStub := &handlerProtectorStub{}
	router := gin.New()
	handler := NewHandler(serviceStub, nil, protectorStub)
	router.POST("/checkin", func(c *gin.Context) {
		c.Set(string(middleware.ContextKeyUser), middleware.AuthSubject{UserID: 42})
		handler.Checkin(c)
	})

	request := httptest.NewRequest(http.MethodPost, "/checkin", strings.NewReader(`{"turnstile_token":"proof-token"}`))
	request.Header.Set("Content-Type", "application/json")
	writer := httptest.NewRecorder()
	router.ServeHTTP(writer, request)

	require.Equal(t, http.StatusOK, writer.Code)
	require.Equal(t, int64(42), protectorStub.userID)
	require.Equal(t, "proof-token", protectorStub.proof.TurnstileToken)
	require.Equal(t, int64(42), serviceStub.checkinUserID)
}

func TestHandlerCheckinUsesTrustedClientIP(t *testing.T) {
	gin.SetMode(gin.TestMode)
	for _, tc := range []struct {
		name           string
		trustForwarded bool
		trustedProxies []string
		remoteAddr     string
		headers        map[string]string
		wantIP         string
	}{
		{
			name:       "ignores spoofed forwarding headers without compatibility mode",
			remoteAddr: "203.0.113.20:4321",
			headers: map[string]string{
				"CF-Connecting-IP": "1.1.1.1",
				"X-Real-IP":        "1.2.3.4",
				"X-Forwarded-For":  "8.8.8.8",
			},
			wantIP: "203.0.113.20",
		},
		{
			name:           "uses configured trusted proxy chain",
			trustedProxies: []string{"127.0.0.1"},
			remoteAddr:     "127.0.0.1:4321",
			headers: map[string]string{
				"X-Forwarded-For": "8.8.8.8",
			},
			wantIP: "8.8.8.8",
		},
		{
			name:           "ignores forwarded headers even when compatibility mode is enabled",
			trustForwarded: true,
			remoteAddr:     "203.0.113.20:4321",
			headers: map[string]string{
				"X-Real-IP": "1.2.3.4",
			},
			wantIP: "203.0.113.20",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			cfg := &config.Config{}
			cfg.SetTrustForwardedIPForAPIKeyACL(tc.trustForwarded)

			serviceStub := &handlerServiceStub{}
			protectorStub := &handlerProtectorStub{}
			router := gin.New()
			require.NoError(t, router.SetTrustedProxies(tc.trustedProxies))
			router.Use(middleware.SessionBindingContext(cfg))
			handler := NewHandler(serviceStub, nil, protectorStub)
			router.POST("/checkin", func(c *gin.Context) {
				c.Set(string(middleware.ContextKeyUser), middleware.AuthSubject{UserID: 42})
				handler.Checkin(c)
				require.Equal(t, ippkg.GetTrustedClientIP(c), protectorStub.remoteIP)
			})

			request := httptest.NewRequest(http.MethodPost, "/checkin", strings.NewReader(`{}`))
			request.Header.Set("Content-Type", "application/json")
			for name, value := range tc.headers {
				request.Header.Set(name, value)
			}
			request.RemoteAddr = tc.remoteAddr
			writer := httptest.NewRecorder()
			router.ServeHTTP(writer, request)

			require.Equal(t, http.StatusOK, writer.Code)
			require.Equal(t, tc.wantIP, protectorStub.remoteIP)
		})
	}
}

func TestHandlerCheckinStopsBeforeRewardWhenProtectionFails(t *testing.T) {
	gin.SetMode(gin.TestMode)
	serviceStub := &handlerServiceStub{}
	protectorStub := &handlerProtectorStub{err: &rateLimitError{
		err:        ErrCheckinRateLimited,
		retryAfter: 75 * time.Second,
	}}
	router := gin.New()
	handler := NewHandler(serviceStub, nil, protectorStub)
	router.POST("/checkin", func(c *gin.Context) {
		c.Set(string(middleware.ContextKeyUser), middleware.AuthSubject{UserID: 42})
		handler.Checkin(c)
	})

	request := httptest.NewRequest(http.MethodPost, "/checkin", strings.NewReader(`{}`))
	request.Header.Set("Content-Type", "application/json")
	writer := httptest.NewRecorder()
	router.ServeHTTP(writer, request)

	require.Equal(t, http.StatusTooManyRequests, writer.Code)
	require.Equal(t, "75", writer.Header().Get("Retry-After"))
	require.Zero(t, serviceStub.checkinUserID)
}

func TestHandlerLuckCheckinStopsBeforeRewardWhenProtectionFails(t *testing.T) {
	gin.SetMode(gin.TestMode)
	serviceStub := &handlerServiceStub{}
	protectorStub := &handlerProtectorStub{err: &rateLimitError{
		err:        ErrCheckinAutomationSuspected,
		retryAfter: 24 * time.Hour,
	}}
	router := gin.New()
	handler := NewHandler(serviceStub, nil, protectorStub)
	router.POST("/checkin/luck", func(c *gin.Context) {
		c.Set(string(middleware.ContextKeyUser), middleware.AuthSubject{UserID: 42})
		handler.LuckCheckin(c)
	})

	request := httptest.NewRequest(http.MethodPost, "/checkin/luck", strings.NewReader(`{"bet_amount":2.5,"use_max_balance":true}`))
	request.Header.Set("Content-Type", "application/json")
	writer := httptest.NewRecorder()
	router.ServeHTTP(writer, request)

	require.Equal(t, http.StatusTooManyRequests, writer.Code)
	require.Equal(t, "86400", writer.Header().Get("Retry-After"))
	require.Zero(t, serviceStub.luckUserID)
}

func TestHandlerAutomationCooldownPrecedesBothRewards(t *testing.T) {
	gin.SetMode(gin.TestMode)
	for _, path := range []string{"/checkin", "/checkin/luck"} {
		t.Run(path, func(t *testing.T) {
			serviceStub := &handlerServiceStub{}
			captcha := &captchaVerifierStub{}
			protector, err := NewProtector(captcha, &protectionLimiterStub{}, cadenceRiskStub{retryAfter: time.Hour + time.Millisecond})
			require.NoError(t, err)
			handler := NewHandler(serviceStub, nil, protector)
			router := gin.New()
			router.POST(path, func(c *gin.Context) {
				c.Set(string(middleware.ContextKeyUser), middleware.AuthSubject{UserID: 42})
				if path == "/checkin" {
					handler.Checkin(c)
				} else {
					handler.LuckCheckin(c)
				}
			})
			request := httptest.NewRequest(http.MethodPost, path, strings.NewReader(`{"bet_amount":2.5,"turnstile_token":"unused-proof"}`))
			request.Header.Set("Content-Type", "application/json")
			writer := httptest.NewRecorder()
			router.ServeHTTP(writer, request)

			require.Equal(t, http.StatusTooManyRequests, writer.Code)
			require.Equal(t, "3601", writer.Header().Get("Retry-After"))
			require.Contains(t, writer.Body.String(), "CHECKIN_AUTOMATION_SUSPECTED")
			require.Contains(t, writer.Body.String(), `"retry_after_seconds":"3601"`)
			require.Zero(t, serviceStub.checkinUserID)
			require.Zero(t, serviceStub.luckUserID)
			require.Empty(t, captcha.expectedAction)
		})
	}
}

func TestHandlerLuckCheckinForwardsAuthenticatedRequest(t *testing.T) {
	gin.SetMode(gin.TestMode)
	stub := &handlerServiceStub{}
	router := gin.New()
	handler := NewHandler(stub, nil)
	router.POST("/checkin/luck", func(c *gin.Context) {
		c.Set(string(middleware.ContextKeyUser), middleware.AuthSubject{UserID: 42})
		handler.LuckCheckin(c)
	})

	request := httptest.NewRequest(http.MethodPost, "/checkin/luck", strings.NewReader(`{"bet_amount":2.5,"use_max_balance":true}`))
	request.Header.Set("Content-Type", "application/json")
	writer := httptest.NewRecorder()
	router.ServeHTTP(writer, request)

	require.Equal(t, http.StatusOK, writer.Code)
	require.Equal(t, int64(42), stub.luckUserID)
	require.Equal(t, 2.5, stub.luckBet)
	require.True(t, stub.luckUseMax)
	require.Contains(t, writer.Body.String(), `"reward_amount":3.5`)
}

func TestHandlerLuckCheckinBindsCaptchaProofBeforeReward(t *testing.T) {
	gin.SetMode(gin.TestMode)
	serviceStub := &handlerServiceStub{}
	protectorStub := &handlerProtectorStub{}
	router := gin.New()
	handler := NewHandler(serviceStub, nil, protectorStub)
	router.POST("/checkin/luck", func(c *gin.Context) {
		c.Set(string(middleware.ContextKeyUser), middleware.AuthSubject{UserID: 42})
		handler.LuckCheckin(c)
	})

	request := httptest.NewRequest(http.MethodPost, "/checkin/luck", strings.NewReader(`{
		"bet_amount": 2.5,
		"use_max_balance": true,
		"tencent_captcha_ticket": "ticket-proof",
		"tencent_captcha_randstr": "@randstr"
	}`))
	request.Header.Set("Content-Type", "application/json")
	writer := httptest.NewRecorder()
	router.ServeHTTP(writer, request)

	require.Equal(t, http.StatusOK, writer.Code)
	require.Equal(t, int64(42), protectorStub.userID)
	require.Equal(t, "ticket-proof", protectorStub.proof.TencentTicket)
	require.Equal(t, "@randstr", protectorStub.proof.TencentRandstr)
	require.Equal(t, int64(42), serviceStub.luckUserID)
}

func TestHandlerRejectsUnavailableService(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.GET("/checkin/status", NewHandler(nil, nil).GetStatus)

	request := httptest.NewRequest(http.MethodGet, "/checkin/status", nil)
	writer := httptest.NewRecorder()
	router.ServeHTTP(writer, request)

	require.Equal(t, http.StatusServiceUnavailable, writer.Code)
}

func TestModuleRegistersEstablishedCheckinRoutes(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	module := NewModule(&handlerServiceStub{}, nil)
	module.RegisterRoutes(router.Group("/api/v1"))

	routes := make(map[string]struct{})
	for _, route := range router.Routes() {
		routes[route.Method+" "+route.Path] = struct{}{}
	}

	for _, route := range []string{
		"POST /api/v1/checkin",
		"POST /api/v1/checkin/luck",
		"GET /api/v1/checkin/status",
		"GET /api/v1/checkin/calendar",
		"GET /api/v1/checkin/blindbox/records",
	} {
		_, ok := routes[route]
		require.Truef(t, ok, "missing module route %s", route)
	}
}
