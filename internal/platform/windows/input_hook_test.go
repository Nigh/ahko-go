//go:build windows

package windows

import "testing"

func TestKeyboardHookSuppressesDownButPassesRelease(t *testing.T) {
	for _, tc := range []struct {
		message uint32
		want    bool
	}{
		{wmKeyDown, true},
		{wmSysKeyDown, true},
		{wmKeyUp, false},
		{wmSysKeyUp, false},
	} {
		if got := shouldSuppressKeyboardMessage(tc.message); got != tc.want {
			t.Errorf("shouldSuppressKeyboardMessage(%#x) = %t, want %t", tc.message, got, tc.want)
		}
	}
}
