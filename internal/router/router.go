package router

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/lxqddd/ATeam/internal/store"
	"github.com/lxqddd/ATeam/internal/textutil"
)

type RouteDecision struct {
	Action  string   `json:"action"`
	Targets []string `json:"targets,omitempty"`
	Reason  string   `json:"reason,omitempty"`
}

func ParseRouteDecision(reply string, valid map[string]bool) (RouteDecision, error) {
	cleaned := strings.TrimSpace(reply)
	if start := strings.Index(cleaned, "```"); start >= 0 {
		if end := strings.LastIndex(cleaned, "```"); end > start+3 {
			cleaned = cleaned[start+3 : end]
			cleaned = strings.TrimPrefix(cleaned, "json")
			cleaned = strings.TrimSpace(cleaned)
		}
	}
	start := strings.Index(cleaned, "{")
	end := strings.LastIndex(cleaned, "}")
	if start < 0 || end <= start {
		return RouteDecision{}, fmt.Errorf("router did not return JSON")
	}

	var decision RouteDecision
	if err := json.Unmarshal([]byte(cleaned[start:end+1]), &decision); err != nil {
		return RouteDecision{}, fmt.Errorf("decode route decision: %w", err)
	}
	decision.Action = strings.ToLower(strings.TrimSpace(decision.Action))
	decision.Reason = strings.TrimSpace(decision.Reason)

	switch decision.Action {
	case "answer":
		decision.Targets = nil
		return decision, nil
	case "delegate":
		targets := make([]string, 0, len(decision.Targets))
		seen := map[string]bool{}
		for _, target := range decision.Targets {
			if valid[target] && !seen[target] {
				seen[target] = true
				targets = append(targets, target)
			}
		}
		if len(targets) == 0 {
			return RouteDecision{}, fmt.Errorf("router returned no valid targets")
		}
		decision.Targets = targets
		return decision, nil
	default:
		return RouteDecision{}, fmt.Errorf("unknown route action: %s", decision.Action)
	}
}

func BuildRouterPrompt(
	roster []store.Agent,
	recent []store.Message,
	names map[string]string,
	userMessage, previousResponder string,
) string {
	var builder strings.Builder
	builder.WriteString("你是 ATeam 的主 Agent。根据团队花名册和最近会话，决定由哪位成员回答用户的最新消息。\n\n")
	builder.WriteString("团队花名册：\n")
	if len(roster) == 0 {
		builder.WriteString("（暂无成员）\n")
	}
	for _, agent := range roster {
		builder.WriteString("- id=")
		builder.WriteString(agent.ID)
		builder.WriteString(" | 名字=")
		builder.WriteString(agent.Name)
		builder.WriteString(" | 角色=")
		builder.WriteString(agent.Role)
		builder.WriteString(" | 简介=")
		builder.WriteString(textutil.TruncateRunes(agent.Description, 200))
		builder.WriteString("\n")
	}

	if previousResponder != "" {
		name := names[previousResponder]
		if name == "" {
			name = previousResponder
		}
		builder.WriteString("\n上一位回答者：")
		builder.WriteString(name)
		builder.WriteString("\n")
	}

	builder.WriteString("\n最近会话：\n")
	start := len(recent) - 20
	if start < 0 {
		start = 0
	}
	for _, message := range recent[start:] {
		switch message.Role {
		case "user":
			builder.WriteString("[用户] ")
		case "agent":
			name := names[message.AgentID]
			if name == "" {
				name = "已删除成员"
			}
			builder.WriteString("[")
			builder.WriteString(name)
			builder.WriteString("] ")
		default:
			continue
		}
		builder.WriteString(textutil.TruncateRunes(message.Content, 1000))
		builder.WriteString("\n")
	}

	builder.WriteString("\n用户最新消息：\n")
	builder.WriteString(userMessage)
	builder.WriteString("\n\n只输出严格 JSON，不要 Markdown：\n")
	builder.WriteString(`{"action":"delegate","targets":["<成员 id>"],"reason":"一句话理由"}`)
	builder.WriteString("\n或\n")
	builder.WriteString(`{"action":"answer","reason":"没有合适的成员，由我回答"}`)
	builder.WriteString("\n规则：targets 只能来自花名册 id；没有合适成员时用 answer。")
	return builder.String()
}
