// Package entity holds the chatbot's domain types.
package entity

import (
	"errors"
	"fmt"
	"regexp"
	"strings"
)

// OtherIntent means "none of the workspace's intents"; such messages go to
// the fallback instead of a prepared answer.
const (
	OtherIntent      = "other"
	otherDescription = "ข้อความที่ไม่ตรงกับหัวข้อใดเลย เช่น คุยเรื่องอื่น หรือไม่เกี่ยวกับการเช่าห้อง"
)

// Intent is one kind of question the bot has a prepared answer for.
type Intent struct {
	Key         string   `json:"key"`
	Description string   `json:"description"`
	Examples    []string `json:"examples"`
}

// Criteria is what a classifier is told about the intent.
func (i Intent) Criteria() string {
	if len(i.Examples) == 0 {
		return i.Description
	}
	return i.Description + " ตัวอย่าง: " + strings.Join(i.Examples, " | ")
}

// WithOther returns the intents followed by OtherIntent: everything a
// classifier may choose from.
func WithOther(intents []Intent) []Intent {
	return append(append([]Intent{}, intents...), Intent{Key: OtherIntent, Description: otherDescription})
}

var intentKey = regexp.MustCompile(`^[a-z][a-z0-9_]{0,39}$`)

// ValidateIntents checks that keys are usable and unique and each intent is described.
func ValidateIntents(intents []Intent) error {
	if len(intents) == 0 {
		return errors.New("no intents")
	}
	seen := map[string]bool{}
	for _, i := range intents {
		switch {
		case !intentKey.MatchString(i.Key):
			return fmt.Errorf("intent key %q: use lowercase letters, digits and _", i.Key)
		case i.Key == OtherIntent:
			return fmt.Errorf("intent key %q is reserved", OtherIntent)
		case seen[i.Key]:
			return fmt.Errorf("intent %q appears twice", i.Key)
		case strings.TrimSpace(i.Description) == "":
			return fmt.Errorf("intent %q has no description", i.Key)
		}
		seen[i.Key] = true
	}
	return nil
}

// Classification is a classifier's answer for one message.
type Classification struct {
	Intent string // an intent's key, or OtherIntent
	// Confidence is from 0 to 1. How much it can be trusted differs by
	// classifier, so compare thresholds per classifier.
	Confidence   float64
	Model        string // the model that answered
	InputTokens  int
	OutputTokens int
}
