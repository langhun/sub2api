package service

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
)

type affiliateCodeTestRepo struct {
	AffiliateRepository
	codes []AffiliateCode
	label string
}

func (r *affiliateCodeTestRepo) ListAffiliateCodes(context.Context, int64) ([]AffiliateCode, error) {
	return r.codes, nil
}

func (r *affiliateCodeTestRepo) CreateAffiliateCode(_ context.Context, _ int64, label string) (*AffiliateCode, error) {
	r.label = label
	return &AffiliateCode{Label: label}, nil
}

func TestCreateAffiliateCodeValidatesLabelAndLimit(t *testing.T) {
	repo := &affiliateCodeTestRepo{}
	svc := &AffiliateService{repo: repo}
	code, err := svc.CreateAffiliateCode(context.Background(), 8, "  推特  ")
	require.NoError(t, err)
	require.Equal(t, "推特", repo.label)
	require.Equal(t, "推特", code.Label)

	_, err = svc.CreateAffiliateCode(context.Background(), 8, "  ")
	require.ErrorIs(t, err, ErrAffiliateCodeLabel)

	repo.codes = make([]AffiliateCode, affiliateCodesLimit+1)
	_, err = svc.CreateAffiliateCode(context.Background(), 8, "另一个渠道")
	require.ErrorIs(t, err, ErrAffiliateCodeLimit)
}
