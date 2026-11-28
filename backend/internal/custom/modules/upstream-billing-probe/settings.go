package upstreambillingprobe

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
	"github.com/Wei-Shaw/sub2api/internal/service"
)

const settingKey = service.SettingKeyUpstreamBillingProbeSettings

// Settings controls the periodic upstream billing probe runner.
type Settings struct {
	Enabled         bool `json:"enabled"`
	IntervalMinutes int  `json:"interval_minutes"`
}

// SettingsStore is the module's narrow persistence port for its single global setting.
type SettingsStore interface {
	Get(ctx context.Context) (string, error)
	Set(ctx context.Context, value string) error
}

// SettingsService owns probe setting defaults, validation, and serialization.
type SettingsService struct{ store SettingsStore }

func NewSettingsService(store SettingsStore) *SettingsService { return &SettingsService{store: store} }

func (s *SettingsService) Get(ctx context.Context) (Settings, error) {
	defaults := Settings{Enabled: true, IntervalMinutes: upstreamBillingProbeDefaultIntervalMinutes}
	if s == nil || s.store == nil {
		return defaults, nil
	}
	value, err := s.store.Get(ctx)
	if err != nil {
		if errors.Is(err, service.ErrSettingNotFound) {
			return defaults, nil
		}
		return Settings{}, fmt.Errorf("get upstream billing probe settings: %w", err)
	}
	if strings.TrimSpace(value) == "" {
		return defaults, nil
	}
	settings := defaults
	if err := json.Unmarshal([]byte(value), &settings); err != nil {
		return Settings{}, fmt.Errorf("parse upstream billing probe settings: %w", err)
	}
	if settings.IntervalMinutes == 0 {
		settings.IntervalMinutes = defaults.IntervalMinutes
	}
	normalizeUpstreamBillingProbeSettings(&settings)
	return settings, nil
}

func (s *SettingsService) Set(ctx context.Context, settings Settings) error {
	if s == nil || s.store == nil {
		return fmt.Errorf("setting repository is unavailable")
	}
	if settings.IntervalMinutes < upstreamBillingProbeMinIntervalMinutes || settings.IntervalMinutes > upstreamBillingProbeMaxIntervalMinutes {
		return infraerrors.BadRequest(
			"INVALID_UPSTREAM_BILLING_PROBE_INTERVAL",
			fmt.Sprintf("interval_minutes must be between %d and %d", upstreamBillingProbeMinIntervalMinutes, upstreamBillingProbeMaxIntervalMinutes),
		)
	}
	normalizeUpstreamBillingProbeSettings(&settings)
	data, err := json.Marshal(settings)
	if err != nil {
		return fmt.Errorf("marshal upstream billing probe settings: %w", err)
	}
	return s.store.Set(ctx, string(data))
}
