package models

import (
	"testing"
	"time"
)

func TestSubscriptionIsEntitled(t *testing.T) {
	now := time.Date(2026, 6, 7, 12, 0, 0, 0, time.UTC)
	future := now.Add(24 * time.Hour)
	past := now.Add(-24 * time.Hour)

	cases := []struct {
		name string
		sub  *Subscription
		want bool
	}{
		{"nil", nil, false},
		{"active no end", &Subscription{Status: SubActive}, true},
		{"active future end", &Subscription{Status: SubActive, CurrentPeriodEnd: &future}, true},
		{"active expired end", &Subscription{Status: SubActive, CurrentPeriodEnd: &past}, false},
		{"trialing", &Subscription{Status: SubTrialing, CurrentPeriodEnd: &future}, true},
		{"past_due", &Subscription{Status: SubPastDue, CurrentPeriodEnd: &future}, false},
		{"canceled", &Subscription{Status: SubCanceled}, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := tc.sub.IsEntitled(now); got != tc.want {
				t.Errorf("IsEntitled = %v, want %v", got, tc.want)
			}
		})
	}
}
