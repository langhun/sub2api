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
	s.BlockAccountScheduling(account, until, reason)
	repo := s.accountRepo
	if repo == nil && s.rateLimitService != nil {
		repo = s.rateLimitService.accountRepo
	}
	if repo == nil {
		return
	}
	if err := repo.SetTempUnschedulable(ctx, account.ID, until, reason); err != nil {
		slog.Warn("openai_quota_cooldown_persist_failed", "account_id", account.ID, "error", err)
		return
	}
	slog.Warn("openai_quota_cooldown", "account_id", account.ID, "until", until)
}
