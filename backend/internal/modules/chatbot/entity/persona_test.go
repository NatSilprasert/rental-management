package entity

import (
	"strings"
	"testing"
)

func TestPersonas(t *testing.T) {
	if len(Personas) != 4 {
		t.Fatalf("%d characters", len(Personas))
	}
	seen := map[Personality]bool{}
	for _, p := range Personas {
		if seen[p.Key] || p.Name == "" || p.ThaiName == "" || p.Self == "" || p.Style == "" {
			t.Errorf("%+v", p)
		}
		seen[p.Key] = true
		if got, ok := PersonaFor(p.Key); !ok || got.Name != p.Name {
			t.Errorf("%s isn't found by its key", p.Name)
		}
		// A woman's replies end in ค่ะ and a man's in ครับ, never the other.
		wrong := []string{"ครับ"}
		if !p.Female {
			wrong = []string{"ค่ะ", "นะคะ"}
		}
		for _, text := range []string{p.GreetingText, p.OffTopicText, p.HandoffText, p.Style} {
			for _, w := range wrong {
				if strings.Contains(text, w) && !strings.Contains(text, "ค่ะ/") && !strings.Contains(text, "ครับ/") {
					t.Errorf("%s says %q: %s", p.Name, w, text)
				}
			}
		}
		// The greeting introduces the bot by name and says whose assistant it is.
		if !strings.Contains(p.GreetingText, "{bot}") || !strings.Contains(p.GreetingText, "{business}") || !strings.Contains(p.GreetingText, "ผู้ช่วย") {
			t.Errorf("%s's greeting: %s", p.Name, p.GreetingText)
		}
		if p.Particle() != map[bool]string{true: "ค่ะ", false: "ครับ"}[p.Female] {
			t.Errorf("%s's particle: %s", p.Name, p.Particle())
		}
	}
	if _, ok := PersonaFor("grok"); ok {
		t.Error("an unknown character was found")
	}
	if p, ok := PersonaFor(DefaultPersonality); !ok || p.Name != "Alice" {
		t.Errorf("default: %+v", p)
	}
	// Settings with an unknown character fall back to the default one.
	if got := (Settings{Personality: "grok"}).Persona(); got.Key != DefaultPersonality {
		t.Errorf("fallback: %+v", got)
	}
}
