// Package logincaptcha owns the site's login-only CAPTCHA policy.
package logincaptcha

import (
	"context"

	"github.com/Wei-Shaw/sub2api/internal/service"
)

type actionVerifier interface {
	VerifyActionCaptchaIfEnabled(context.Context, service.CaptchaProof, string) error
}

type policy struct{ actions actionVerifier }

func (p policy) Verify(ctx context.Context, proof service.CaptchaProof, remoteIP string) error {
	// Reuse the upstream OAuth/Passkey action verifier: Tencent and Aliyun
	// still apply, but a registration Turnstile switch does not gate login.
	return p.actions.VerifyActionCaptchaIfEnabled(ctx, proof, remoteIP)
}

func Configure(auth *service.AuthService) {
	if auth != nil {
		auth.SetLoginCaptchaVerifier(policy{actions: auth})
	}
}
