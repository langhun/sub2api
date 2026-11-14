package upstreamfinance

import (
	"strconv"
	"testing"
	"time"
)

func TestNewAPIRateReadsLatestConsumptionNotCurrentPrice(t *testing.T) {
	now := time.Unix(1800000100, 0)
	body := []byte(`{"success":true,"data":[
 {"type":2,"created_at":1800000000,"group":"discount","model_name":"gpt-5","other":"{\"group_ratio\":0.8,\"user_group_ratio\":0.08,\"model_ratio\":9}"},
 {"type":1,"created_at":1800000090,"other":"{\"group_ratio\":99}"},
 {"type":2,"created_at":1799999900,"group":"old","other":"{\"group_ratio\":2}"}
 ]}`)
	got := parseNewAPIRate(body, now)
	if got.Status != "observed" || got.Value == nil || *got.Value != 0.08 || got.Group != "discount" || got.Model != "gpt-5" {
		t.Fatalf("unexpected observation: %#v", got)
	}
	if got.ObservedAt == nil || got.ObservedAt.Unix() != 1800000000 || got.Source != "/api/log/token" {
		t.Fatalf("missing provenance: %#v", got)
	}
}

func TestNewAPIRateRejectsGuessesAndInvalidResponses(t *testing.T) {
	for _, body := range []string{
		`{"success":true,"data":[]}`,
		`{"success":false,"message":"secret","data":[{"type":2,"created_at":1800000000,"other":"{\"group_ratio\":1}"}]}`,
		`{"data":[{"type":2,"created_at":1800000000,"other":"{\"group_ratio\":1}"}]}`,
		`{"success":true,"group_ratio":{"default":0.1},"data":[]}`,
		`{"success":true,"data":[{"type":2,"created_at":1800000000,"other":"{\"model_ratio\":0.1}"}]}`,
		`{"success":true,"data":[{"type":2,"created_at":1800000000,"other":"{\"group_ratio\":0.1,\"user_group_ratio\":-2}"}]}`,
		`{"success":true,"data":[{"type":2,"created_at":1800000000,"other":"{\"group_ratio\":-1}"}]}`,
		`{"success":true,"data":[{"type":2,"created_at":1800000000,"other":"{\"group_ratio\":\"NaN\"}"}]}`,
		`{"success":true,"data":[{"type":2,"created_at":1900000000,"other":"{\"group_ratio\":0.1}"}]}`,
		`{"success":true,"data":[{"type":2,"other":"{\"group_ratio\":0.1}"}]}`,
		`{"success":true,"data":[{"type":2,"created_at":1800000000,"other":"broken"},{"type":2,"created_at":1799999900,"other":"{\"group_ratio\":0.1}"}]}`,
		`<html>not an API</html>`,
	} {
		t.Run(body, func(t *testing.T) {
			got := parseNewAPIRate([]byte(body), time.Unix(1800000100, 0))
			if got.Status == "observed" || got.Value != nil {
				t.Fatalf("must not invent a rate: %#v", got)
			}
		})
	}
}

func TestNewAPIRateZeroAndNoUserOverride(t *testing.T) {
	for _, tc := range []struct {
		other string
		want  float64
	}{
		{`{"group_ratio":0.8,"user_group_ratio":-1}`, 0.8},
		{`{"group_ratio":0.8,"user_group_ratio":0}`, 0},
		{`{"group_ratio":0}`, 0},
	} {
		// "other" is a JSON-encoded string in the official token-log API.
		body := []byte(`{"success":true,"data":[{"type":2,"created_at":1800000000,"other":` + strconv.Quote(tc.other) + `}]}`)
		got := parseNewAPIRate(body, time.Unix(1800000100, 0))
		if got.Status != "observed" || got.Value == nil || *got.Value != tc.want {
			t.Fatalf("other=%s: %#v", tc.other, got)
		}
	}
}
