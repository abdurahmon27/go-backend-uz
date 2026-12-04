package realtime

import (
	"errors"
	"testing"
)

func TestCursorTask(t *testing.T) {
	for _, tc := range []struct {
		text string
		want int64
		bad  bool
	}{
		{"", 0, false}, {"0", 0, false}, {"1", 1, false}, {"42", 42, false}, {"00042", 42, false}, {"000", 0, false}, {"9223372036854775807", 9223372036854775807, false},
		{"-1", 0, true}, {"+1", 0, true}, {" 1", 0, true}, {"1x", 0, true}, {"1\n", 0, true}, {"9223372036854775808", 0, true},
	} {
		got, err := ParseCursor(tc.text)
		if tc.bad && (got != 0 || !errors.Is(err, ErrCursor)) {
			t.Errorf("Last-Event-ID %q uchun 0 va ErrCursor kerak, hozir %d, xato=%v", tc.text, got, err)
		}
		if !tc.bad && (err != nil || got != tc.want) {
			t.Errorf("Last-Event-ID %q uchun %d kerak, hozir %d, xato=%v", tc.text, tc.want, got, err)
		}
	}
}
