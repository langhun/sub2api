//go:build unit

package service

import (
	"context"
	"errors"
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/stretchr/testify/require"
)

func TestCustomBrandIdentityPublicSettings(t *testing.T) {
	for _, name := range []string{"", "Sub2API", "  Sub2API  ", "DaiGua", "My Site"} {
		t.Run(name, func(t *testing.T) {
			repo := &settingPublicRepoStub{values: map[string]string{SettingKeySiteName: name}}
			svc := NewSettingService(repo, &config.Config{})
			settings, err := svc.GetPublicSettings(context.Background())
			require.NoError(t, err)
			want := "DaiGua"
			if name == "My Site" {
				want = name
			}
			require.Equal(t, want, settings.SiteName)
			require.Equal(t, "/custom/brand-identity/logo.svg", settings.SiteLogo)
		})
	}
}

func TestCustomBrandIdentityPreservesExplicitLogoAndUnrelatedSettings(t *testing.T) {
	svc := NewSettingService(&settingPublicRepoStub{values: map[string]string{
		SettingKeySiteName: "My Site",
		SettingKeySiteLogo: "https://example.com/logo.png",
	}}, &config.Config{})
	settings, err := svc.GetPublicSettings(context.Background())
	require.NoError(t, err)
	require.Equal(t, "https://example.com/logo.png", settings.SiteLogo)
	require.Equal(t, "Sub2API", svc.getStringOrDefault(map[string]string{"other": "Sub2API"}, "other", "fallback"))
}

func TestCustomBrandIdentityEmailSiteName(t *testing.T) {
	for _, name := range []string{"", "Sub2API", "My Site"} {
		t.Run(name, func(t *testing.T) {
			svc := NewSettingService(&settingRepoStub{values: map[string]string{SettingKeySiteName: name}}, &config.Config{})
			siteName := svc.GetSiteName(context.Background())
			want := "DaiGua"
			if name == "My Site" {
				want = name
			}
			require.Equal(t, want, siteName)
			email := (&EmailService{}).buildVerifyCodeEmailBody("123456", siteName)
			require.Contains(t, email, "<h1>"+want+"</h1>")
			require.NotContains(t, email, "Sub2API")
		})
	}
	svc := NewSettingService(&settingRepoStub{err: errors.New("unavailable")}, &config.Config{})
	require.Equal(t, "DaiGua", svc.GetSiteName(context.Background()))
}

func TestCustomBrandIdentityModerationEmailSiteName(t *testing.T) {
	for _, name := range []string{"", "Sub2API", "My Site"} {
		t.Run(name, func(t *testing.T) {
			svc := &ContentModerationService{settingRepo: &settingRepoStub{
				values: map[string]string{SettingKeySiteName: name},
			}}
			want := "DaiGua"
			if name == "My Site" {
				want = name
			}
			require.Equal(t, want, svc.siteName(context.Background()))
		})
	}
}

func TestCustomBrandIdentityUserVisibleAPICopy(t *testing.T) {
	for _, model := range []string{"custom-model", "deepseek-v4", "grok-4", "claude-sonnet-4-5", "gpt-5.6"} {
		t.Run(model, func(t *testing.T) {
			descriptor := newConfiguredCodexModelDescriptor(model)
			require.Contains(t, descriptor.Description, "DaiGua")
			require.NotContains(t, descriptor.Description, "Sub2API")
		})
	}
	var gateway *OpenAIGatewayService
	_, _, err := gateway.prepareLiveAttestation(context.Background())
	require.Error(t, err)
	require.NotContains(t, err.Error(), "Sub2API")
}
