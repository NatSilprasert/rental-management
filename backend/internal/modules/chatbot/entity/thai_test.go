package entity

import (
	"testing"
	"time"
)

func TestThaiDate(t *testing.T) {
	if got := ThaiDate(time.Date(2027, 1, 1, 0, 0, 0, 0, time.UTC)); got != "1 มกราคม 2570" {
		t.Errorf("got %q", got)
	}
	if got := ThaiDate(time.Date(2026, 12, 31, 0, 0, 0, 0, time.UTC)); got != "31 ธันวาคม 2569" {
		t.Errorf("got %q", got)
	}
}
