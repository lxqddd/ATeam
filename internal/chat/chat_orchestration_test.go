package chat

import (
	"context"
	"encoding/json"
	"errors"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/lxqddd/ATeam/internal/agent"
	"github.com/lxqddd/ATeam/internal/store"
)

type chatTestEnv struct {
	svc       *ChatService
	messages  *store.MessageRepo
	advances  map[string]int64
	confirmed map[string]bool
	toolLogs  []store.ToolLog
	reset     []string
	stats     map[string]agent.SessionStats
	mu        sync.Mutex
}

func newChatTestEnv(
	t *testing.T,
	members []store.Agent,
	router func(context.Context, string, string) (string, error),
	newRunner func(context.Context, string, string) (*agent.Runner, func(), error),
) *chatTestEnv {
	t.Helper()
	db, err := store.Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	if err := store.Migrate(db); err != nil {
		t.Fatal(err)
	}
	providerRepo := store.NewProviderRepo(db)
	if _, err := providerRepo.CreateProvider(store.Provider{
		ID: "provider-1", Kind: "custom", ProviderKey: "test",
		Name: "Test", APIType: "openai-completions", Enabled: true,
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := providerRepo.UpsertModel(store.Model{
		ID: "model-1", ProviderID: "provider-1", ModelKey: "test-model",
		DisplayName: "Test Model", Enabled: true,
	}); err != nil {
		t.Fatal(err)
	}
	agentRepo := store.NewAgentRepo(db)
	for _, member := range members {
		if member.IsSystem {
			continue
		}
		if _, err := agentRepo.Create(member); err != nil {
			t.Fatal(err)
		}
	}

	env := &chatTestEnv{
		messages:  store.NewMessageRepo(db),
		advances:  map[string]int64{},
		confirmed: map[string]bool{},
		stats:     map[string]agent.SessionStats{},
	}
	env.svc = NewChatService(ChatOptions{
		Messages:       env.messages,
		Conversations:  store.NewConversationRepo(db),
		ConversationID: "__default__",
		Responder:      func(string) (string, error) { return leadAgentID, nil },
		NewRunner:      newRunner,
		Members:        func(string) ([]store.Agent, error) { return members, nil },
		Router:         router,
		Cursor:         func(string, string) (int64, error) { return 0, nil },
		Advance: func(_ string, agentID string, seq int64) error {
			env.mu.Lock()
			env.advances[agentID] = seq
			env.mu.Unlock()
			return nil
		},
		ResetSession: func(_ string, agentID string) error {
			env.mu.Lock()
			env.reset = append(env.reset, agentID)
			env.mu.Unlock()
			return nil
		},
		ToolsConfirmed: func(_ string, agentID string) (bool, error) {
			env.mu.Lock()
			defer env.mu.Unlock()
			return env.confirmed[agentID], nil
		},
		SetToolsConfirmed: func(_ string, agentID string) error {
			env.mu.Lock()
			env.confirmed[agentID] = true
			env.mu.Unlock()
			return nil
		},
		RecordToolLogs: func(logs []store.ToolLog) error {
			env.mu.Lock()
			env.toolLogs = append(env.toolLogs, logs...)
			env.mu.Unlock()
			return nil
		},
		SessionStats: func(
			ctx context.Context, runner *agent.Runner,
		) (*agent.SessionStats, error) {
			return runner.Stats(ctx)
		},
		RecordAgentUsage: func(
			_ string, agentID string, stats agent.SessionStats,
		) error {
			env.mu.Lock()
			env.stats[agentID] = stats
			env.mu.Unlock()
			return nil
		},
	})
	return env
}

type chatEvents struct {
	created chan Message
	updated chan Message
	users   chan Message
	routing chan RoutingEvent
	confirm chan ToolConfirmationEvent
	done    chan Message
	stopped chan Message
}

func attachChatEvents(svc *ChatService) *chatEvents {
	events := &chatEvents{
		created: make(chan Message, 32),
		updated: make(chan Message, 32),
		users:   make(chan Message, 32),
		routing: make(chan RoutingEvent, 32),
		confirm: make(chan ToolConfirmationEvent, 32),
		done:    make(chan Message, 32),
		stopped: make(chan Message, 32),
	}
	svc.emitFn = func(_ string, data any) {
		switch value := data.(type) {
		case Message:
			switch {
			case value.Role == "user":
				events.users <- value
			case value.Status == "streaming":
				events.created <- value
			default:
				events.updated <- value
				if value.Status == "done" {
					events.done <- value
				}
				if value.Status == "stopped" {
					events.stopped <- value
				}
			}
		case RoutingEvent:
			events.routing <- value
		case ToolConfirmationEvent:
			events.confirm <- value
		}
	}
	return events
}

type controlledRun struct {
	events  chan json.RawMessage
	agentID string
}

type controlledClient struct {
	events  chan json.RawMessage
	prompts chan string
}

func (c *controlledClient) Prompt(_ context.Context, text string) error {
	c.prompts <- text
	return nil
}

func (c *controlledClient) Events() <-chan json.RawMessage { return c.events }
func (c *controlledClient) ExitError() error               { return nil }
func (c *controlledClient) Close() error                   { return nil }
func (c *controlledClient) Call(context.Context, string) (json.RawMessage, error) {
	return nil, nil
}

func controlledRunner() (
	func(context.Context, string, string) (*agent.Runner, func(), error),
	chan *controlledRun,
	chan string,
) {
	runs := make(chan *controlledRun, 8)
	prompts := make(chan string, 8)
	newRunner := func(_ context.Context, _, agentID string) (*agent.Runner, func(), error) {
		run := &controlledRun{events: make(chan json.RawMessage), agentID: agentID}
		runs <- run
		return agent.NewRunner(&controlledClient{
			events: run.events, prompts: prompts,
		}), func() {}, nil
	}
	return newRunner, runs, prompts
}

func completeRun(run *controlledRun, text string) {
	run.events <- json.RawMessage(`{"type":"message_update","assistantMessageEvent":{"type":"text_delta","delta":"` + text + `"}}`)
	run.events <- json.RawMessage(`{"type":"agent_settled"}`)
	close(run.events)
}

func orchestrationMembers() []store.Agent {
	return []store.Agent{
		{ID: leadAgentID, Name: "主 Agent", IsSystem: true, Enabled: true},
		{ID: "a", Name: "Alice", Role: "架构师", ModelID: "model-1", ToolsLevel: "none", Enabled: true},
		{ID: "b", Name: "Bob", Role: "前端", ModelID: "model-1", ToolsLevel: "none", Enabled: true},
		{ID: "c", Name: "Cara", Role: "运维", ModelID: "model-1", ToolsLevel: "full", Enabled: true},
		{ID: "d", Name: "Dave", Role: "文档", ModelID: "model-1", ToolsLevel: "readonly", Enabled: true},
	}
}

func waitMessage[T any](t *testing.T, channel <-chan T) T {
	t.Helper()
	select {
	case message := <-channel:
		return message
	case <-time.After(2 * time.Second):
		t.Fatal("timeout waiting for event")
		var zero T
		return zero
	}
}

func TestMentionsRunAgentsInParallel(t *testing.T) {
	newRunner, runs, prompts := controlledRunner()
	routeCalled := false
	env := newChatTestEnv(t, orchestrationMembers(),
		func(context.Context, string, string) (string, error) {
			routeCalled = true
			return "", errors.New("router should not be called")
		},
		newRunner,
	)
	events := attachChatEvents(env.svc)

	userID, err := env.svc.SendMessage("__default__", "帮我看看", []string{"a", "b"})
	if err != nil {
		t.Fatal(err)
	}

	first := waitMessage(t, events.created)
	second := waitMessage(t, events.created)
	if first.AgentID == second.AgentID {
		t.Fatalf("expected two different agents, got %q twice", first.AgentID)
	}

	runA := <-runs
	runB := <-runs
	for i := 0; i < 2; i++ {
		prompt := waitMessage(t, prompts)
		if !strings.Contains(prompt, "[用户] 帮我看看") {
			t.Fatalf("prompt missing user message:\n%s", prompt)
		}
	}
	completeRun(runA, "A")
	completeRun(runB, "B")
	waitMessage(t, events.done)
	waitMessage(t, events.done)

	if routeCalled {
		t.Fatal("router must be skipped when agents are mentioned")
	}
	messages, err := env.svc.GetMessages("__default__")
	if err != nil {
		t.Fatal(err)
	}
	if messages[0].ID != userID || messages[0].Route == nil ||
		messages[0].Route.Action != "delegate" ||
		len(messages[0].Route.Targets) != 2 {
		t.Fatalf("unexpected route: %#v", messages[0].Route)
	}
}

func TestQueueDispatchesNextRound(t *testing.T) {
	newRunner, runs, _ := controlledRunner()
	env := newChatTestEnv(t, []store.Agent{
		{ID: leadAgentID, Name: "主 Agent", IsSystem: true, Enabled: true},
	}, func(context.Context, string, string) (string, error) {
		return `{"action":"answer","reason":"no members"}`, nil
	}, newRunner)
	events := attachChatEvents(env.svc)

	if _, err := env.svc.SendMessage("__default__", "first", nil); err != nil {
		t.Fatal(err)
	}
	firstCreated := waitMessage(t, events.created)
	firstRun := <-runs

	secondID, err := env.svc.SendMessage("__default__", "second", nil)
	if err != nil {
		t.Fatal(err)
	}
	messages, err := env.svc.GetMessages("__default__")
	if err != nil {
		t.Fatal(err)
	}
	if len(messages) != 3 {
		t.Fatalf("unexpected message count before dequeue: %#v", messages)
	}
	if messages[2].ID != secondID || messages[2].Status != "pending" {
		t.Fatalf("queued message not pending: %#v", messages[2])
	}

	completeRun(firstRun, "ok")
	if done := waitMessage(t, events.done); done.ID != firstCreated.ID {
		t.Fatalf("unexpected done message: %#v", done)
	}

	for {
		update := waitMessage(t, events.users)
		if update.ID == secondID && update.Status == "done" {
			break
		}
	}
	secondCreated := waitMessage(t, events.created)
	if secondCreated.AgentID != leadAgentID {
		t.Fatalf("second round agent = %q", secondCreated.AgentID)
	}
	secondRun := <-runs
	completeRun(secondRun, "ok")
	waitMessage(t, events.done)
}

func TestRetryReusesFailedMessage(t *testing.T) {
	attempt := 0
	newRunner := func(context.Context, string, string) (*agent.Runner, func(), error) {
		attempt++
		if attempt == 1 {
			return agent.NewRunner(&failingPromptClient{
				err: errors.New("boom"),
			}), func() {}, nil
		}
		events := make(chan json.RawMessage, 2)
		events <- json.RawMessage(`{"type":"message_update","assistantMessageEvent":{"type":"text_delta","delta":"recovered"}}`)
		events <- json.RawMessage(`{"type":"agent_settled"}`)
		close(events)
		return agent.NewRunner(&fakeAgentClient{events: events}), func() {}, nil
	}
	env := newChatTestEnv(t, orchestrationMembers(),
		func(context.Context, string, string) (string, error) {
			return `{"action":"delegate","targets":["a"]}`, nil
		},
		newRunner,
	)
	events := attachChatEvents(env.svc)

	if _, err := env.svc.SendMessage("__default__", "retry me", nil); err != nil {
		t.Fatal(err)
	}
	failed := waitMessage(t, events.updated)
	if failed.Status != "error" {
		t.Fatalf("expected error status, got %q", failed.Status)
	}
	if err := env.svc.RetryMessage(failed.ID); err != nil {
		t.Fatal(err)
	}
	recovered := waitMessage(t, events.done)
	if recovered.ID != failed.ID || recovered.Content != "recovered" {
		t.Fatalf("retry did not reuse message: %#v", recovered)
	}
	messages, err := env.svc.GetMessages("__default__")
	if err != nil {
		t.Fatal(err)
	}
	if len(messages) != 2 {
		t.Fatalf("retry created extra messages: %d", len(messages))
	}
}

type failingPromptClient struct {
	err error
}

func (c *failingPromptClient) Prompt(context.Context, string) error { return c.err }
func (c *failingPromptClient) Events() <-chan json.RawMessage       { return nil }
func (c *failingPromptClient) ExitError() error                     { return nil }
func (c *failingPromptClient) Close() error                         { return nil }
func (c *failingPromptClient) Call(context.Context, string) (json.RawMessage, error) {
	return nil, nil
}

func TestRerouteCancelsOldTarget(t *testing.T) {
	newRunner, runs, prompts := controlledRunner()
	env := newChatTestEnv(t, orchestrationMembers(),
		func(context.Context, string, string) (string, error) {
			return `{"action":"delegate","targets":["a"],"reason":"arch"}`, nil
		},
		newRunner,
	)
	events := attachChatEvents(env.svc)

	userID, err := env.svc.SendMessage("__default__", "design", nil)
	if err != nil {
		t.Fatal(err)
	}
	created := waitMessage(t, events.created)
	if created.AgentID != "a" {
		t.Fatalf("agent = %q", created.AgentID)
	}
	<-runs
	waitMessage(t, prompts)

	if err := env.svc.RerouteMessage(userID, "b"); err != nil {
		t.Fatal(err)
	}
	stopped := waitMessage(t, events.stopped)
	if stopped.ID != created.ID || stopped.AgentID != "a" {
		t.Fatalf("unexpected stopped message: %#v", stopped)
	}
	rerouted := waitMessage(t, events.created)
	if rerouted.AgentID != "b" {
		t.Fatalf("rerouted agent = %q", rerouted.AgentID)
	}
	runB := <-runs
	waitMessage(t, prompts)
	completeRun(runB, "done")
	waitMessage(t, events.done)

	messages, err := env.svc.GetMessages("__default__")
	if err != nil {
		t.Fatal(err)
	}
	route := messages[0].Route
	if route == nil || route.Reason != reasonRerouteRequested || !route.Rerouted ||
		len(route.Targets) != 1 || route.Targets[0] != "b" {
		t.Fatalf("unexpected route: %#v", route)
	}
}

func TestStopSingleParallelReply(t *testing.T) {
	newRunner, runs, prompts := controlledRunner()
	env := newChatTestEnv(t, orchestrationMembers(), nil, newRunner)
	events := attachChatEvents(env.svc)

	if _, err := env.svc.SendMessage("__default__", "both", []string{"a", "b"}); err != nil {
		t.Fatal(err)
	}
	first := waitMessage(t, events.created)
	waitMessage(t, events.created)
	runByAgent := map[string]*controlledRun{}
	for i := 0; i < 2; i++ {
		run := runsFor(t, runs)
		runByAgent[run.agentID] = run
	}
	waitMessage(t, prompts)
	waitMessage(t, prompts)

	if err := env.svc.StopMessage(first.ID); err != nil {
		t.Fatal(err)
	}
	stopped := waitMessage(t, events.stopped)
	if stopped.ID != first.ID {
		t.Fatalf("stopped message = %q, want %q", stopped.ID, first.ID)
	}

	var remaining string
	if first.AgentID == "a" {
		remaining = "b"
	} else {
		remaining = "a"
	}
	completeRun(runByAgent[remaining], "ok")
	done := waitMessage(t, events.done)
	if done.AgentID != remaining {
		t.Fatalf("remaining agent did not finish: %#v", done)
	}
}

func runsFor(t *testing.T, runs chan *controlledRun) *controlledRun {
	t.Helper()
	select {
	case run := <-runs:
		return run
	case <-time.After(2 * time.Second):
		t.Fatal("timeout waiting for run")
		return nil
	}
}

func TestRerouteToLead(t *testing.T) {
	newRunner, runs, prompts := controlledRunner()
	env := newChatTestEnv(t, orchestrationMembers(),
		func(context.Context, string, string) (string, error) {
			return `{"action":"delegate","targets":["a"]}`, nil
		},
		newRunner,
	)
	events := attachChatEvents(env.svc)

	userID, err := env.svc.SendMessage("__default__", "design", nil)
	if err != nil {
		t.Fatal(err)
	}
	waitMessage(t, events.created)
	<-runs
	waitMessage(t, prompts)

	if err := env.svc.RerouteMessage(userID, leadAgentID); err != nil {
		t.Fatal(err)
	}
	waitMessage(t, events.stopped)
	leadCreated := waitMessage(t, events.created)
	if leadCreated.AgentID != leadAgentID {
		t.Fatalf("lead agent = %q", leadCreated.AgentID)
	}
	leadRun := runsFor(t, runs)
	waitMessage(t, prompts)
	completeRun(leadRun, "lead answer")
	waitMessage(t, events.done)

	messages, err := env.svc.GetMessages("__default__")
	if err != nil {
		t.Fatal(err)
	}
	route := messages[0].Route
	if route == nil || route.Action != "answer" || !route.Rerouted {
		t.Fatalf("unexpected reroute route: %#v", route)
	}
}

func immediateChatRunner(text string) func(context.Context, string, string) (*agent.Runner, func(), error) {
	return func(context.Context, string, string) (*agent.Runner, func(), error) {
		events := make(chan json.RawMessage, 2)
		events <- json.RawMessage(`{"type":"message_update","assistantMessageEvent":{"type":"text_delta","delta":"` + text + `"}}`)
		events <- json.RawMessage(`{"type":"agent_settled"}`)
		close(events)
		return agent.NewRunner(&fakeAgentClient{events: events}), func() {}, nil
	}
}

func TestToolConfirmationOnlyBlocksFullAgent(t *testing.T) {
	env := newChatTestEnv(t, orchestrationMembers(), nil,
		immediateChatRunner("ok"))
	events := attachChatEvents(env.svc)

	if _, err := env.svc.SendMessage("__default__", "go", []string{"a", "c"}); err != nil {
		t.Fatal(err)
	}
	var createdA, createdC Message
	for i := 0; i < 2; i++ {
		message := waitMessage(t, events.created)
		if message.AgentID == "a" {
			createdA = message
		}
		if message.AgentID == "c" {
			createdC = message
		}
	}
	if createdA.ID == "" || createdC.ID == "" {
		t.Fatalf("missing created messages: %#v %#v", createdA, createdC)
	}

	// The non-full agent finishes while the full agent waits for confirmation.
	done := waitMessage(t, events.done)
	if done.AgentID != "a" {
		t.Fatalf("unexpected completed agent: %#v", done)
	}
	confirmation := waitMessage(t, events.confirm)
	if confirmation.AgentID != "c" || confirmation.MessageID != createdC.ID {
		t.Fatalf("unexpected confirmation: %#v", confirmation)
	}
	select {
	case extra := <-events.done:
		t.Fatalf("full agent ran before confirmation: %#v", extra)
	case <-time.After(50 * time.Millisecond):
	}

	if err := env.svc.ConfirmTools("__default__", "c", true); err != nil {
		t.Fatal(err)
	}
	if done := waitMessage(t, events.done); done.AgentID != "c" {
		t.Fatalf("unexpected completed agent: %#v", done)
	}
	env.mu.Lock()
	confirmed := env.confirmed["c"]
	env.mu.Unlock()
	if !confirmed {
		t.Fatal("confirmation was not persisted")
	}

	// The confirmation is remembered for the next run of the same agent.
	if _, err := env.svc.SendMessage("__default__", "again", []string{"c"}); err != nil {
		t.Fatal(err)
	}
	if done := waitMessage(t, events.done); done.AgentID != "c" {
		t.Fatalf("unexpected completed agent: %#v", done)
	}
	select {
	case <-events.confirm:
		t.Fatal("confirmation should be remembered per conversation and agent")
	default:
	}
}

type usageClient struct {
	events chan json.RawMessage
	stats  json.RawMessage
}

func (c *usageClient) Prompt(context.Context, string) error { return nil }
func (c *usageClient) Events() <-chan json.RawMessage       { return c.events }
func (c *usageClient) ExitError() error                     { return nil }
func (c *usageClient) Close() error                         { return nil }
func (c *usageClient) Call(context.Context, string) (json.RawMessage, error) {
	return c.stats, nil
}

func TestChatPersistsUsageAndStats(t *testing.T) {
	newRunner := func(context.Context, string, string) (*agent.Runner, func(), error) {
		events := make(chan json.RawMessage, 2)
		events <- json.RawMessage(`{"type":"message_end","message":{"role":"assistant","usage":{"input":10,"output":5,"cacheRead":2,"cacheWrite":1,"totalTokens":18,"cost":{"total":0.002}}}}`)
		events <- json.RawMessage(`{"type":"agent_settled"}`)
		close(events)
		return agent.NewRunner(&usageClient{
			events: events,
			stats: json.RawMessage(
				`{"tokens":{"input":100,"output":20,"total":120},"cost":0.5,"contextUsage":{"tokens":500,"contextWindow":1000,"percent":50}}`,
			),
		}), func() {}, nil
	}
	env := newChatTestEnv(t, orchestrationMembers(), nil, newRunner)
	events := attachChatEvents(env.svc)

	if _, err := env.svc.SendMessage("__default__", "count", []string{"a"}); err != nil {
		t.Fatal(err)
	}
	done := waitMessage(t, events.done)
	if done.Usage == nil || done.Usage.Total != 18 || done.Usage.Cost != 0.002 {
		t.Fatalf("unexpected message usage: %#v", done.Usage)
	}

	messages, err := env.svc.GetMessages("__default__")
	if err != nil {
		t.Fatal(err)
	}
	if messages[1].Usage == nil || messages[1].Usage.Input != 10 {
		t.Fatalf("usage not persisted: %#v", messages[1].Usage)
	}

	env.mu.Lock()
	stats := env.stats["a"]
	env.mu.Unlock()
	if stats.Tokens.Total != 120 || stats.Cost != 0.5 ||
		stats.ContextUsage == nil || stats.ContextUsage.Percent == nil ||
		*stats.ContextUsage.Percent != 50 {
		t.Fatalf("stats not recorded: %#v", stats)
	}
}

func TestToolExecutionWritesLogs(t *testing.T) {
	newRunner := func(context.Context, string, string) (*agent.Runner, func(), error) {
		events := make(chan json.RawMessage, 4)
		events <- json.RawMessage(`{"type":"message_update","assistantMessageEvent":{"type":"toolcall_end","toolCall":{"id":"c1","name":"read","arguments":{"path":"a.go"}}}}`)
		events <- json.RawMessage(`{"type":"tool_execution_end","toolCallId":"c1","toolName":"read","result":{"content":[{"type":"text","text":"file body"}]},"isError":false}`)
		events <- json.RawMessage(`{"type":"message_update","assistantMessageEvent":{"type":"text_delta","delta":"done"}}`)
		events <- json.RawMessage(`{"type":"agent_settled"}`)
		close(events)
		return agent.NewRunner(&fakeAgentClient{events: events}), func() {}, nil
	}
	env := newChatTestEnv(t, orchestrationMembers(), nil, newRunner)
	events := attachChatEvents(env.svc)

	if _, err := env.svc.SendMessage("__default__", "read it", []string{"a"}); err != nil {
		t.Fatal(err)
	}
	waitMessage(t, events.done)

	env.mu.Lock()
	logs := append([]store.ToolLog(nil), env.toolLogs...)
	env.mu.Unlock()
	if len(logs) != 1 {
		t.Fatalf("got %d tool logs, want 1", len(logs))
	}
	log := logs[0]
	if log.ToolName != "read" || log.Result != "file body" || log.IsError ||
		!strings.Contains(log.Arguments, `"path":"a.go"`) ||
		log.ConversationID != "__default__" || log.AgentID != "a" {
		t.Fatalf("unexpected tool log: %#v", log)
	}
}

func TestToolConfirmationDeniedStopsAgent(t *testing.T) {
	newRunner, runs, prompts := controlledRunner()
	env := newChatTestEnv(t, orchestrationMembers(), nil, newRunner)
	events := attachChatEvents(env.svc)

	if _, err := env.svc.SendMessage("__default__", "go", []string{"c"}); err != nil {
		t.Fatal(err)
	}
	waitMessage(t, events.confirm)
	if err := env.svc.ConfirmTools("__default__", "c", false); err != nil {
		t.Fatal(err)
	}
	failed := waitMessage(t, events.updated)
	if failed.Status != "error" || failed.Error == "" {
		t.Fatalf("unexpected message: %#v", failed)
	}
	select {
	case <-runs:
		t.Fatal("agent ran after confirmation was denied")
	case <-prompts:
		t.Fatal("agent prompted after confirmation was denied")
	case <-time.After(100 * time.Millisecond):
	}
}

func TestReadonlyToolsSkipConfirmation(t *testing.T) {
	newRunner, runs, _ := controlledRunner()
	env := newChatTestEnv(t, orchestrationMembers(), nil, newRunner)
	events := attachChatEvents(env.svc)

	if _, err := env.svc.SendMessage("__default__", "go", []string{"d"}); err != nil {
		t.Fatal(err)
	}
	run := <-runs
	select {
	case <-events.confirm:
		t.Fatal("readonly agent should not require confirmation")
	default:
	}
	completeRun(run, "ok")
	waitMessage(t, events.done)
}

func TestBlockedToolMarkupResetsSession(t *testing.T) {
	newRunner := func(context.Context, string, string) (*agent.Runner, func(), error) {
		events := make(chan json.RawMessage, 3)
		events <- json.RawMessage(`{"type":"message_update","assistantMessageEvent":{"type":"text_delta","delta":"我先看一下。"}}`)
		events <- json.RawMessage(`{"type":"message_update","assistantMessageEvent":{"type":"text_delta","delta":"<｜DSML｜ calls>"}}`)
		events <- json.RawMessage(`{"type":"agent_settled"}`)
		close(events)
		return agent.NewRunner(&fakeAgentClient{events: events}), func() {}, nil
	}
	env := newChatTestEnv(t, orchestrationMembers(), nil, newRunner)
	events := attachChatEvents(env.svc)

	if _, err := env.svc.SendMessage("__default__", "analyze", []string{"a"}); err != nil {
		t.Fatal(err)
	}
	updated := waitMessage(t, events.updated)
	if updated.Status != "error" || updated.Content != "" || updated.Error == "" {
		t.Fatalf("unexpected blocked message: %#v", updated)
	}
	env.mu.Lock()
	reset := append([]string(nil), env.reset...)
	advanced := env.advances["a"]
	env.mu.Unlock()
	if len(reset) != 1 || reset[0] != "a" {
		t.Fatalf("session was not reset: %#v", reset)
	}
	if advanced != 0 {
		t.Fatalf("cursor advanced to %d on blocked output", advanced)
	}
}

func TestBlockedToolMarkupSpanningDeltasResetsSession(t *testing.T) {
	newRunner := func(context.Context, string, string) (*agent.Runner, func(), error) {
		events := make(chan json.RawMessage, 4)
		events <- json.RawMessage(`{"type":"message_update","assistantMessageEvent":{"type":"text_delta","delta":"我先看一下。"}}`)
		events <- json.RawMessage(`{"type":"message_update","assistantMessageEvent":{"type":"text_delta","delta":"<｜DSM"}}`)
		events <- json.RawMessage(`{"type":"message_update","assistantMessageEvent":{"type":"text_delta","delta":"L｜ calls>"}}`)
		events <- json.RawMessage(`{"type":"agent_settled"}`)
		close(events)
		return agent.NewRunner(&fakeAgentClient{events: events}), func() {}, nil
	}
	env := newChatTestEnv(t, orchestrationMembers(), nil, newRunner)
	events := attachChatEvents(env.svc)

	if _, err := env.svc.SendMessage("__default__", "analyze", []string{"a"}); err != nil {
		t.Fatal(err)
	}
	updated := waitMessage(t, events.updated)
	if updated.Status != "error" || updated.Content != "" || updated.Error == "" {
		t.Fatalf("unexpected blocked message: %#v", updated)
	}
	env.mu.Lock()
	reset := append([]string(nil), env.reset...)
	advanced := env.advances["a"]
	env.mu.Unlock()
	if len(reset) != 1 || reset[0] != "a" {
		t.Fatalf("session was not reset: %#v", reset)
	}
	if advanced != 0 {
		t.Fatalf("cursor advanced to %d on blocked output", advanced)
	}
}
