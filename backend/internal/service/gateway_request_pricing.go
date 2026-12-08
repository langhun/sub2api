package service

import (
	"context"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/pkg/ctxkey"
	"github.com/Wei-Shaw/sub2api/internal/pkg/timezone"
)

type gatewayTokenRequestPricingAtCtxKey struct{}
type gatewayTokenRequestBillingGroupCtxKey struct{}
type smartRoutingRequestPricingAtCtxKey struct{}

// WithSmartRoutingRequestPricingAt carries the ingress pricing instant into
// either native handler. Each handler still installs its own billing group.
func WithSmartRoutingRequestPricingAt(ctx context.Context, pricingAt time.Time) context.Context {
	return context.WithValue(ctx, smartRoutingRequestPricingAtCtxKey{}, pricingAt)
}

func requestPricingInstant(ctx context.Context) time.Time {
	if ctx != nil {
		if at, ok := ctx.Value(smartRoutingRequestPricingAtCtxKey{}).(time.Time); ok && !at.IsZero() {
			return at
		}
	}
	return timezone.Now()
}

// WithGatewayTokenRequestPricing marks a shared-gateway request as token billed
// and freezes the downstream pricing instant for its whole lifetime. Media and
// metadata-only handlers deliberately do not call this helper.
func WithGatewayTokenRequestPricing(ctx context.Context) (context.Context, time.Time) {
	if ctx == nil {
		ctx = context.Background()
	}
	pricingAt := requestPricingInstant(ctx)
	ctx = context.WithValue(ctx, gatewayTokenRequestPricingAtCtxKey{}, pricingAt)
	// 调度过程中可能因 fallback/composite 路由覆盖 ctxkey.Group；计费 D 仍必须
	// 使用认证时刻的父分组，和最终 RecordUsage 的计费归属保持一致。
	if group, ok := ctx.Value(ctxkey.Group).(*Group); ok && IsGroupContextValid(group) {
		ctx = context.WithValue(ctx, gatewayTokenRequestBillingGroupCtxKey{}, group)
	}
	return ctx, pricingAt
}

// WithGatewayGroupPricingContext reapplies a shared-gateway request's frozen
// pricing instant after smart routing selects a candidate group. The explicit
// billing-group snapshot is refreshed from ctxkey.Group so the candidate's
// multiplier is used by the profit gate without changing the request's
// original pricing timestamp.
func (s *GatewayService) WithGatewayGroupPricingContext(ctx context.Context, groupID *int64, pricingAt time.Time) context.Context {
	if ctx == nil {
		ctx = context.Background()
	}
	if pricingAt.IsZero() {
		pricingAt = timezone.Now()
	}
	ctx = context.WithValue(ctx, gatewayTokenRequestPricingAtCtxKey{}, pricingAt)
	if groupID != nil {
		if group, ok := ctx.Value(ctxkey.Group).(*Group); ok && IsGroupContextValid(group) && group.ID == *groupID {
			ctx = context.WithValue(ctx, gatewayTokenRequestBillingGroupCtxKey{}, group)
		}
	}
	return s.withGatewayProfitControlGate(ctx, groupID)
}

func gatewayTokenRequestPricingAtFromContext(ctx context.Context) (time.Time, bool) {
	if ctx == nil {
		return time.Time{}, false
	}
	pricingAt, ok := ctx.Value(gatewayTokenRequestPricingAtCtxKey{}).(time.Time)
	return pricingAt, ok && !pricingAt.IsZero()
}

// GatewayTokenRequestPricingAtFromContext exposes the frozen instant to
// handlers before they detach asynchronous usage-recording work.
func GatewayTokenRequestPricingAtFromContext(ctx context.Context) time.Time {
	pricingAt, _ := gatewayTokenRequestPricingAtFromContext(ctx)
	return pricingAt
}

// RequestPricingAtFromContext returns the frozen request pricing timestamp from
// either the OpenAI gateway or shared gateway request context.
func RequestPricingAtFromContext(ctx context.Context) time.Time {
	if ctx != nil {
		if pricingAt, ok := ctx.Value(openAIPricingAtCtxKey{}).(time.Time); ok && !pricingAt.IsZero() {
			return pricingAt
		}
	}
	return GatewayTokenRequestPricingAtFromContext(ctx)
}

func gatewayTokenRequestBillingGroupFromContext(ctx context.Context) *Group {
	if ctx == nil {
		return nil
	}
	group, _ := ctx.Value(gatewayTokenRequestBillingGroupCtxKey{}).(*Group)
	if IsGroupContextValid(group) {
		return group
	}
	return nil
}
