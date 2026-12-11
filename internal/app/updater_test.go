package app

import (
	"testing"
	"time"

	"github.com/Nigh/ahko-go/internal/config"
)

func TestDueForUpdateCheck(t *testing.T) {
	now := time.Now().UTC()
	cases := []struct {
		name string
		last string
		want bool
	}{
		{name: "missing", want: true},
		{name: "invalid", last: "not-a-time", want: true},
		{name: "recent", last: now.Add(-23 * time.Hour).Format(time.RFC3339), want: false},
		{name: "old", last: now.Add(-25 * time.Hour).Format(time.RFC3339), want: true},
		{name: "future clock", last: now.Add(time.Hour).Format(time.RFC3339), want: true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			cfg := config.Config{Extra: map[string]map[string]string{"update": {"last": tc.last}}}
			if got := dueForUpdateCheck(cfg); got != tc.want {
				t.Fatalf("dueForUpdateCheck() = %v, want %v", got, tc.want)
			}
		})
	}
}
