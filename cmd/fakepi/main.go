package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"strconv"
	"strings"
	"time"
)

type command struct {
	ID      string `json:"id"`
	Type    string `json:"type"`
	Message string `json:"message"`
}

func main() {
	appendFile(os.Args[0]+".start.log", "start\n")
	appendFile(os.Args[0]+".env.log", strings.Join(os.Environ(), "\n")+"\n")
	hang := fileExists(os.Args[0] + ".hang")
	flood := fileExists(os.Args[0] + ".flood")
	if hang {
		spawnChild(os.Args[0] + ".child.pid")
	}
	if len(os.Args) > 1 && os.Args[1] == "die" {
		fmt.Fprintln(os.Stderr, "fakepi died on startup")
		time.Sleep(50 * time.Millisecond)
		os.Exit(3)
	}
	if len(os.Args) > 1 && os.Args[1] == "crash-key" {
		fmt.Fprintf(os.Stderr, "auth failed: key=%s\n", os.Getenv("ANTHROPIC_API_KEY"))
		time.Sleep(100 * time.Millisecond)
		os.Exit(7)
	}
	if len(os.Args) > 1 && os.Args[1] == "crash-env" {
		key := ""
		if len(os.Args) > 2 {
			key = os.Args[2]
		}
		fmt.Fprintf(os.Stderr, "startup failed: %s=%s\n", key, os.Getenv(key))
		time.Sleep(100 * time.Millisecond)
		os.Exit(7)
	}
	crash := len(os.Args) > 1 && os.Args[1] == "crash"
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
			if flood {
				// Simulate a busy agent whose event stream outpaces the host.
				floodStream(enc)
				continue
			}
			if marker := os.Args[0] + ".crash-once"; fileExists(marker) {
				_ = os.Remove(marker)
				crashStream(enc)
			}
			if crash {
				crashStream(enc)
			}
			stream(enc, cmd.Message)
		case "abort":
			appendFile(os.Args[0]+".abort.log", "abort\n")
			if hang {
				// Simulate a pi process that ignores abort and keeps working.
				continue
			}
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
	if hang {
		// Ignore stdin EOF so the kill path can be exercised.
		select {}
	}
}

func spawnChild(pidPath string) {
	if runtime.GOOS == "windows" {
		return
	}
	child := exec.Command("sleep", "120")
	if err := child.Start(); err != nil {
		return
	}
	_ = os.WriteFile(pidPath, []byte(strconv.Itoa(child.Process.Pid)), 0o600)
	go func() { _ = child.Wait() }()
}

func appendFile(path, text string) {
	file, err := os.OpenFile(path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o600)
	if err != nil {
		return
	}
	_, _ = file.WriteString(text)
	_ = file.Close()
}

func fileExists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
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

func crashStream(enc *json.Encoder) {
	emit(enc, map[string]any{
		"type": "message_update",
		"assistantMessageEvent": map[string]any{
			"type": "text_delta", "contentIndex": 0, "delta": "partial reply",
		},
	})
	fmt.Fprintln(os.Stderr, "fakepi crashed: boom")
	time.Sleep(100 * time.Millisecond)
	os.Exit(7)
}

func floodStream(enc *json.Encoder) {
	for i := 0; i < 5000; i++ {
		emit(enc, map[string]any{
			"type": "message_update",
			"assistantMessageEvent": map[string]any{
				"type": "text_delta", "contentIndex": 0,
				"delta": fmt.Sprintf("chunk-%d", i),
			},
		})
	}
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
