package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"strings"
)

type command struct {
	ID      string `json:"id"`
	Type    string `json:"type"`
	Message string `json:"message"`
}

func main() {
	scanner := bufio.NewScanner(os.Stdin)
	scanner.Buffer(make([]byte, 64*1024), 16<<20)
	enc := json.NewEncoder(os.Stdout)

	for scanner.Scan() {
		var cmd command
		if err := json.Unmarshal(scanner.Bytes(), &cmd); err != nil {
			continue
		}
		switch cmd.Type {
		case "prompt":
			respond(enc, cmd, true, "")
			stream(enc, cmd.Message)
		case "abort":
			respond(enc, cmd, true, "")
			emit(enc, map[string]any{"type": "agent_settled"})
		case "get_state":
			emit(enc, map[string]any{
				"type":    "response",
				"id":      cmd.ID,
				"command": "get_state",
				"success": true,
				"data":    map[string]any{"isStreaming": false},
			})
		default:
			respond(enc, cmd, false, "unsupported command")
		}
	}
}

func respond(enc *json.Encoder, cmd command, success bool, message string) {
	emit(enc, map[string]any{
		"id":      cmd.ID,
		"type":    "response",
		"command": cmd.Type,
		"success": success,
		"error":   message,
	})
}

func stream(enc *json.Encoder, prompt string) {
	emit(enc, map[string]any{"type": "agent_start"})
	emit(enc, map[string]any{"type": "turn_start"})
	emit(enc, map[string]any{
		"type": "message_start",
		"message": map[string]any{
			"role": "assistant", "content": []any{},
		},
	})
	emit(enc, map[string]any{
		"type":                  "message_update",
		"assistantMessageEvent": map[string]any{"type": "text_start", "contentIndex": 0},
	})
	reply := fmt.Sprintf("Fake reply to: %s", strings.TrimSpace(prompt))
	for _, part := range split(reply) {
		emit(enc, map[string]any{
			"type": "message_update",
			"assistantMessageEvent": map[string]any{
				"type": "text_delta", "contentIndex": 0, "delta": part,
			},
		})
	}
	emit(enc, map[string]any{
		"type": "message_update",
		"assistantMessageEvent": map[string]any{
			"type": "text_end", "contentIndex": 0, "content": reply,
		},
	})
	emit(enc, map[string]any{
		"type": "message_end",
		"message": map[string]any{
			"role": "assistant", "content": []any{
				map[string]any{"type": "text", "text": reply},
			},
		},
	})
	emit(enc, map[string]any{
		"type": "turn_end", "message": map[string]any{"role": "assistant"},
	})
	emit(enc, map[string]any{"type": "agent_end", "messages": []any{}})
	emit(enc, map[string]any{"type": "agent_settled"})
}

func split(text string) []string {
	parts := make([]string, 0, len(text)/4+1)
	for len(text) > 0 {
		n := 4
		if len(text) < n {
			n = len(text)
		}
		parts = append(parts, text[:n])
		text = text[n:]
	}
	return parts
}

func emit(enc *json.Encoder, value any) {
	_ = enc.Encode(value)
}
