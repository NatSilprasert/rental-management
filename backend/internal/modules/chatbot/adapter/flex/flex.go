// Package flex builds LINE Flex Messages from the bot's replies.
// https://developers.line.biz/en/docs/messaging-api/using-flex-messages/
package flex

import (
	"encoding/json"
	"fmt"
	"strings"
	"unicode/utf8"

	"rental-management/backend/internal/modules/chatbot/entity"
	"rental-management/backend/internal/modules/chatbot/port"
)

// LINE's limits: 12 bubbles in a carousel, an alt text of up to 1,500
// characters, a button label of up to 40 and a message of up to 300.
const (
	maxBubbles   = 12
	maxAltText   = 1500
	maxLabel     = 40
	maxMessage   = 300
	maxCarouselB = 50 * 1024
)

const (
	muted   = "#697077"
	primary = "#0f62fe"
	problem = "#ba1b23"
)

type obj = map[string]any

func text(s string, extra obj) obj {
	t := obj{"type": "text", "text": s, "wrap": true}
	for k, v := range extra {
		t[k] = v
	}
	return t
}

func truncate(s string, max int) string {
	if utf8.RuneCountInString(s) <= max {
		return s
	}
	return string([]rune(s)[:max-1]) + "…"
}

func bubble(r port.RoomInfo) obj {
	where := []string{"ห้อง " + r.Number}
	if r.Building != "" {
		where = append(where, "ตึก "+r.Building)
	}
	if r.Floor != "" {
		where = append(where, "ชั้น "+r.Floor)
	}
	kind := []string{entity.Thai(entity.RoomTypeThai, r.Type)}
	if r.SizeSqm != nil {
		kind = append(kind, fmt.Sprintf("%g ตร.ม.", *r.SizeSqm))
	}
	body := []any{
		text(r.PropertyName, obj{"weight": "bold", "size": "md"}),
		text(strings.Join(where, " · "), obj{"size": "xs", "color": muted}),
		text(strings.Join(kind, " · "), obj{"size": "xs", "color": muted}),
	}
	if r.Rent != nil {
		body = append(body, text(fmt.Sprintf("฿%s/เดือน", thousands(*r.Rent/100)), obj{"weight": "bold", "size": "lg", "color": primary}))
	}
	if r.Available() {
		when := "ว่าง"
		if r.AvailableFrom != nil {
			when = "ว่างตั้งแต่ " + entity.ThaiDate(*r.AvailableFrom)
		}
		body = append(body, text(when, obj{"size": "xs"}))
	} else {
		body = append(body, text(entity.Thai(entity.StatusThai, r.Status), obj{"size": "xs", "color": problem, "weight": "bold"}))
	}

	b := obj{
		"type": "bubble",
		"size": "kilo",
		"body": obj{"type": "box", "layout": "vertical", "spacing": "sm", "contents": body},
		"footer": obj{"type": "box", "layout": "vertical", "contents": []any{obj{
			"type": "button", "style": "primary", "height": "sm",
			"action": obj{
				"type":  "message",
				"label": truncate("สอบถามห้องนี้", maxLabel),
				"text":  truncate(fmt.Sprintf("ขอรายละเอียดห้อง %s ที่ %s", r.Number, r.PropertyName), maxMessage),
			},
		}}},
	}
	if r.PhotoURL != "" && strings.HasPrefix(r.PhotoURL, "https://") && len(r.PhotoURL) <= 2000 {
		b["hero"] = obj{"type": "image", "url": r.PhotoURL, "size": "full", "aspectRatio": "4:3", "aspectMode": "cover"}
	}
	return b
}

// thousands writes 8500 as "8,500".
func thousands(n int64) string {
	s := fmt.Sprint(n)
	for i := len(s) - 3; i > 0; i -= 3 {
		s = s[:i] + "," + s[i:]
	}
	return s
}

// Rooms makes a carousel with a card for each of the reply's rooms, as the JSON
// to send as a LINE message. It's empty when the reply has no rooms.
func Rooms(reply port.Reply) (string, error) {
	if len(reply.Rooms) == 0 {
		return "", nil
	}
	var bubbles []any
	for _, r := range reply.Rooms[:min(len(reply.Rooms), maxBubbles)] {
		bubbles = append(bubbles, bubble(r))
	}
	alt := reply.Text
	if alt == "" {
		alt = fmt.Sprintf("ห้อง %d ห้อง", len(bubbles))
	}
	data, err := json.Marshal(obj{
		"type":     "flex",
		"altText":  truncate(alt, maxAltText),
		"contents": obj{"type": "carousel", "contents": bubbles},
	})
	if err != nil {
		return "", err
	}
	if len(data) > maxCarouselB {
		return "", fmt.Errorf("flex: the carousel is %d bytes, over LINE's limit", len(data))
	}
	return string(data), nil
}
