package service

import (
	"context"
	"log/slog"
	"time"
)

const openAIAPIKeyQuotaExhaustedCooldown = 10 * time.Minute

func (s *OpenAIGatewayService) cooldownOpenAIAPIKeyQuotaExhausted(ctx context.Context, account *Account) {
	if s == nil || account == nil {
		return
	}
	until := time.Now().Add(openAIAPIKeyQuotaExhaustedCooldown)
	reason := string(openAIAccountQuotaExhaustedReason)
	repo := s.accountRepo
	if repo == nil && s.rateLimitService != nil {
		repo = s.rateLimitService.accountRepo
	}
	if repo == nil {
		s.BlockAccountScheduling(account, until, reason)
		slog.Warn("openai_quota_cooldown_persist_unavailable", "account_id", account.ID)
		return
	}
	applied, err := setTempUnschedulableWithCooldownGeneration(ctx, repo, account, until, reason)
	if err != nil {
		// A transient persistence failure must not leave a known quota-exhausted
		// account eligible for the next request. Keep a bounded in-process
		// protection until the database path recovers. A rejected generation CAS
		// (applied=false, err=nil) is different: that means this snapshot is
		// stale after an explicit clear, so do not reinstall its marker.
		s.BlockAccountScheduling(account, until, reason)
		slog.Warn("openai_quota_cooldown_persist_failed", "account_id", account.ID, "error", err)
		return
	}
	if !applied {
		slog.Warn("openai_quota_cooldown_stale_snapshot", "account_id", account.ID)
		return
	}
	s.BlockAccountScheduling(account, until, reason)
	slog.Warn("openai_quota_cooldown", "account_id", account.ID, "until", until)
}
