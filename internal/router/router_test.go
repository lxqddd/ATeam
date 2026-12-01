package router

import (
	"strings"
	"testing"

	"github.com/lxqddd/ATeam/internal/store"
)

func TestParseRouteDecision(t *testing.T) {
	valid := map[string]bool{"a": true, "b": true}

	tests := []struct {
		name    string
		reply   string
		want    RouteDecision
		wantErr bool
	}{
		{
			name:  "delegate",
			reply: `{"action":"delegate","targets":["a"],"reason":"架构问题"}`,
			want:  RouteDecision{Action: "delegate", Targets: []string{"a"}, Reason: "架构问题"},
		},
		{
			name:  "fenced json",
			reply: "```json\n{\"action\":\"delegate\",\"targets\":[\"b\"]}\n```",
			want:  RouteDecision{Action: "delegate", Targets: []string{"b"}},
		},
		{
			name:  "answer",
			reply: `{"action":"answer","reason":"没有合适的成员"}`,
			want:  RouteDecision{Action: "answer", Reason: "没有合适的成员"},
		},
		{
			name:  "filters unknown and duplicates",
			reply: `{"action":"delegate","targets":["a","missing","a","b"]}`,
			want:  RouteDecision{Action: "delegate", Targets: []string{"a", "b"}},
		},
		{
			name:    "no valid targets",
			reply:   `{"action":"delegate","targets":["missing"]}`,
			wantErr: true,
		},
		{
			name:    "malformed",
			reply:   "I think Alice should answer",
			wantErr: true,
		},
		{
			name:    "unknown action",
			reply:   `{"action":"escalate"}`,
			wantErr: true,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, err := ParseRouteDecision(test.reply, valid)
			if test.wantErr {
				if err == nil {
					t.Fatalf("expected error, got %#v", got)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if got.Action != test.want.Action || got.Reason != test.want.Reason {
				t.Fatalf("got %#v, want %#v", got, test.want)
			}
			if strings.Join(got.Targets, ",") != strings.Join(test.want.Targets, ",") {
				t.Fatalf("targets = %#v, want %#v", got.Targets, test.want.Targets)
			}
		})
	}
}

func TestBuildRouterPrompt(t *testing.T) {
	roster := []store.Agent{
		{ID: "a", Name: "Alice", Role: "架构师", Description: "负责系统设计"},
		{ID: "b", Name: "Bob", Role: "前端"},
	}
	recent := []store.Message{
		{Role: "user", Content: "先聊聊架构"},
		{Role: "agent", AgentID: "a", Content: "我建议分层"},
	}
	names := map[string]string{"a": "Alice", "b": "Bob", "__lead__": "主 Agent"}

	prompt := BuildRouterPrompt(roster, recent, names, "帮我看看登录", "a")
	for _, want := range []string{
		"id=a", "名字=Alice", "角色=架构师", "负责系统设计",
		"id=b", "名字=Bob",
		"[用户] 先聊聊架构", "[Alice] 我建议分层",
		"上一位回答者：Alice",
		"帮我看看登录",
		`"action":"delegate"`, `"action":"answer"`,
	} {
		if !strings.Contains(prompt, want) {
			t.Fatalf("prompt missing %q:\n%s", want, prompt)
		}
	}
}
