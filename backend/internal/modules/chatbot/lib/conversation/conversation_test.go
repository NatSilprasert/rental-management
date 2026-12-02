package conversation

import (
	"strings"
	"testing"

	"rental-management/backend/internal/modules/chatbot/port"
)

func TestRecent(t *testing.T) {
	var long []port.Turn
	for i := range 20 {
		long = append(long, port.Turn{FromTenant: i%2 == 0, Text: " ก "})
	}
	long = append(long, port.Turn{Text: "  "}, port.Turn{Text: strings.Repeat("ข", 900)})
	got := Recent(long)
	if len(got) != port.MaxHistory || got[0].Text != "ก" || len([]rune(got[len(got)-1].Text)) != 500 {
		t.Errorf("kept %d turns: first %q, last %d runes", len(got), got[0].Text, len([]rune(got[len(got)-1].Text)))
	}
}
