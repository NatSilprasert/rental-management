// Package planner implements port.Planner with Gemini: one request reads the
// message and the chat before it, and answers with what the bot should do, as
// JSON. Rooms are sent as properties; the details of the rooms Gemini asks for
// come in a second request.
package planner

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"time"

	"rental-management/backend/internal/modules/chatbot/port"
	"rental-management/backend/internal/platform/ai/gemini"
)

type geminiClient interface {
	Generate(ctx context.Context, req gemini.Request) (gemini.Output, error)
}

type Gemini struct{ client geminiClient }

var _ port.Planner = (*Gemini)(nil)

func New(client geminiClient) *Gemini { return &Gemini{client: client} }

// timeout covers Gemini's retries, so whoever waits isn't kept long.
const timeout = 25 * time.Second

func (g *Gemini) Plan(ctx context.Context, in port.PlanInput) (port.Plan, error) {
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	prompt, err := instructions(in)
	if err != nil {
		return port.Plan{}, err
	}
	out, err := g.client.Generate(ctx, gemini.Request{Instructions: prompt, Input: statement(in), Schema: schema(in), Thinking: gemini.ThinkingMinimal})
	if err != nil {
		return port.Plan{}, err
	}
	plan, err := parse(out.JSON, in)
	if err != nil {
		return port.Plan{}, err
	}
	plan.Model, plan.InputTokens, plan.OutputTokens = out.Model, out.InputTokens, out.OutputTokens
	return plan, nil
}

// statement is what Gemini reads: the message, after the chat so far.
func statement(in port.PlanInput) string {
	if len(in.History) == 0 {
		return "ข้อความของลูกค้า: " + in.Message
	}
	var b strings.Builder
	b.WriteString("บทสนทนาก่อนหน้า:\n")
	for _, t := range in.History {
		who := "บอท"
		if t.FromTenant {
			who = "ลูกค้า"
		}
		b.WriteString(who + ": " + t.Text + "\n")
	}
	b.WriteString("\nข้อความล่าสุดของลูกค้า: " + in.Message)
	return b.String()
}

// answer is the JSON Gemini answers with. Only action, lang and text must be
// there, so it writes no more than it needs: a field left out means none.
type answer struct {
	Action         string   `json:"action"`
	Property       string   `json:"property"`
	ExceptProperty string   `json:"except_property"`
	Rooms          []string `json:"rooms"`
	RoomType       string   `json:"room_type"`
	Bedrooms       *int     `json:"bedrooms"`
	SizeSqm        *float64 `json:"size_sqm"`
	FloorMin       *int     `json:"floor_min"`
	FloorMax       *int     `json:"floor_max"`
	RentMin        *int64   `json:"rent_min"`
	RentMax        *int64   `json:"rent_max"`
	RentAbout      *int64   `json:"rent_about"`
	MoveIn         string   `json:"move_in"`
	NeedRooms      []string `json:"need_rooms"`
	Custom         string   `json:"custom"`
	Handoff        string   `json:"handoff_reason"`
	Lang           string   `json:"lang"`
	Text           string   `json:"text"`
}

func schema(in port.PlanInput) map[string]any {
	str := func(values ...string) map[string]any {
		s := map[string]any{"type": "string"}
		if len(values) > 0 {
			s["enum"] = values
		}
		return s
	}
	list := map[string]any{"type": "array", "items": map[string]any{"type": "string"}}
	integer := map[string]any{"type": "integer"}
	properties := []string{}
	for _, p := range in.Properties {
		properties = append(properties, p.Name)
	}
	customs := []string{}
	for _, c := range in.Customs {
		customs = append(customs, c.Key)
	}
	actions := []string{}
	for _, a := range port.Actions {
		actions = append(actions, string(a))
	}
	reasons := []string{}
	for _, r := range port.HandoffReasons {
		reasons = append(reasons, string(r))
	}
	props := map[string]any{
		"action": str(actions...), "rooms": list, "room_type": str("studio", "duplex", "penthouse"),
		"bedrooms": integer, "size_sqm": map[string]any{"type": "number"}, "floor_min": integer, "floor_max": integer,
		"rent_min": integer, "rent_max": integer, "rent_about": integer, "move_in": map[string]any{"type": "string", "format": "date"},
		"need_rooms": list, "handoff_reason": str(reasons...), "lang": str(), "text": str(),
	}
	if len(properties) > 0 {
		props["property"], props["except_property"] = str(properties...), str(properties...)
	}
	if len(customs) > 0 {
		props["custom"] = str(customs...)
	}
	return map[string]any{"type": "object", "properties": props, "required": []string{"action", "lang", "text"}}
}

// parse turns Gemini's JSON into a plan, keeping only what can be used: a
// property or reply it names must exist.
func parse(raw string, in port.PlanInput) (port.Plan, error) {
	var a answer
	if err := json.Unmarshal([]byte(raw), &a); err != nil {
		return port.Plan{}, fmt.Errorf("planner: unusable answer %.300q: %w", raw, err)
	}
	if !slices.Contains(port.Actions, port.Action(a.Action)) {
		return port.Plan{}, fmt.Errorf("planner: unknown action %q", a.Action)
	}
	known := func(name string) string {
		if slices.ContainsFunc(in.Properties, func(p port.Property) bool { return p.Name == name }) {
			return name
		}
		return ""
	}
	satang := func(baht *int64) *int64 {
		if baht == nil || *baht <= 0 {
			return nil
		}
		s := *baht * 100
		return &s
	}
	positive := func(n *int) *int {
		if n == nil || *n <= 0 {
			return nil
		}
		return n
	}
	plan := port.Plan{
		Action: port.Action(a.Action), Custom: a.Custom, Handoff: port.Reason(a.Handoff),
		Lang: strings.ToLower(strings.TrimSpace(a.Lang)), Text: strings.TrimSpace(a.Text),
		Filters: port.Filters{
			Property: known(a.Property), ExceptProperty: known(a.ExceptProperty), RoomNumbers: upper(a.Rooms),
			RoomType: a.RoomType, FloorMin: positive(a.FloorMin), FloorMax: positive(a.FloorMax),
			RentMin: satang(a.RentMin), RentMax: satang(a.RentMax), RentAbout: satang(a.RentAbout),
		},
		NeedRooms: upper(a.NeedRooms),
	}
	if plan.Lang == "" {
		plan.Lang = "th"
	}
	if a.Bedrooms != nil && *a.Bedrooms >= 0 && a.RoomType == "" {
		plan.Filters.Bedrooms = a.Bedrooms
	}
	if a.SizeSqm != nil && *a.SizeSqm > 0 {
		plan.Filters.SizeSqm = a.SizeSqm
	}
	if day, err := time.Parse(time.DateOnly, a.MoveIn); err == nil {
		plan.Filters.MoveIn = &day
	}
	return plan, nil
}

func upper(numbers []string) []string {
	var out []string
	for _, n := range numbers {
		if n = strings.ToUpper(strings.TrimSpace(n)); n != "" && !slices.Contains(out, n) {
			out = append(out, n)
		}
	}
	return out
}
