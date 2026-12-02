package api

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/lxqddd/ATeam/internal/store"
)

// Without a running Wails application the dialog helpers cannot present a
// picker and must report an error instead of panicking.
func TestDialogHelpersUnavailable(t *testing.T) {
	if _, err := openAvatarFile(); err == nil {
		t.Fatal("expected avatar dialog error without an application")
	}
	if _, err := openBackgroundFile(); err == nil {
		t.Fatal("expected background dialog error without an application")
	}
	if _, err := openWorkspaceDirectory(); err == nil {
		t.Fatal("expected workspace dialog error without an application")
	}
	if _, err := chooseSavePath("export.zip"); err == nil {
		t.Fatal("expected save dialog error without an application")
	}
}

func TestAgentServiceEdges(t *testing.T) {
	svc, agents, providers, _ := newTestAgentService(t)
	_, model := createAgentTestModel(t, providers)

	created, err := svc.CreateAgent(AgentInput{
		Name: "worker", ModelID: model.ID, Enabled: true,
	})
	if err != nil {
		t.Fatal(err)
	}

	for _, input := range []AgentInput{
		{Name: "   "},
		{Name: "bad-thinking", ThinkingLevel: "ultra"},
		{Name: "bad-tools", ToolsLevel: "everything"},
	} {
		if _, err := svc.CreateAgent(input); err == nil {
			t.Fatalf("expected validation error for %#v", input)
		}
	}
	if _, err := svc.UpdateAgent("missing", AgentInput{Name: "x"}); err == nil {
		t.Fatal("expected error updating a missing agent")
	}
	if _, err := svc.UpdateAgent(created.ID, AgentInput{Name: "  "}); err == nil {
		t.Fatal("expected validation error on update")
	}

	duplicate, err := svc.DuplicateAgent(created.ID)
	if err != nil {
		t.Fatal(err)
	}
	if duplicate.ID == created.ID ||
		!strings.HasSuffix(duplicate.Name, " 副本") ||
		duplicate.ModelID != model.ID {
		t.Fatalf("unexpected duplicate: %#v", duplicate)
	}
	if _, err := svc.DuplicateAgent("__lead__"); err == nil {
		t.Fatal("expected system agent duplicate error")
	}

	if err := svc.SetAgentEnabled(created.ID, false); err != nil {
		t.Fatal(err)
	}
	reloaded, err := agents.Get(created.ID)
	if err != nil {
		t.Fatal(err)
	}
	if reloaded.Enabled {
		t.Fatal("agent should be disabled")
	}
	if err := svc.SetAgentEnabled("__lead__", false); err == nil {
		t.Fatal("expected system agent enable error")
	}
	if err := svc.SetAgentEnabled("missing", false); err == nil {
		t.Fatal("expected missing agent enable error")
	}

	if _, err := svc.PickAvatar("__lead__"); err == nil {
		t.Fatal("expected system agent avatar error")
	}
	svc.openImage = func() (string, error) { return "", errors.New("dialog failed") }
	if _, err := svc.PickAvatar(created.ID); err == nil {
		t.Fatal("expected dialog error")
	}
	svc.openImage = func() (string, error) { return "   ", nil }
	unchanged, err := svc.PickAvatar(created.ID)
	if err != nil {
		t.Fatal(err)
	}
	if unchanged.AvatarPath != "" {
		t.Fatalf("avatar should be unchanged: %s", unchanged.AvatarPath)
	}

	badFile := filepath.Join(t.TempDir(), "bad.png")
	if err := os.WriteFile(badFile, []byte("not an image"), 0o600); err != nil {
		t.Fatal(err)
	}
	svc.openImage = func() (string, error) { return badFile, nil }
	if _, err := svc.PickAvatar(created.ID); err == nil {
		t.Fatal("expected image decode error")
	}

	if _, err := svc.ClearAvatar("__lead__"); err == nil {
		t.Fatal("expected system agent clear error")
	}
	if _, err := svc.ClearAvatar(created.ID); err != nil {
		t.Fatalf("clear without avatar: %v", err)
	}
}

func TestProviderServiceThinWrappers(t *testing.T) {
	svc, repo, _, _ := newTestProviderService(t)
	provider, err := repo.CreateProvider(store.Provider{
		Kind: "preset", PresetKey: "deepseek", ProviderKey: "deepseek",
		Name: "DeepSeek", BaseURL: "https://api.deepseek.com",
		APIType: "openai-completions", EnvVar: "DEEPSEEK_API_KEY", Enabled: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	model, err := repo.UpsertModel(store.Model{
		ProviderID: provider.ID, ModelKey: "deepseek-chat",
		DisplayName: "DeepSeek Chat", ContextWindow: 128000,
		MaxTokens: 8192, InputModalities: `["text"]`, Enabled: true,
	})
	if err != nil {
		t.Fatal(err)
	}

	providers, err := svc.ListProviders()
	if err != nil || len(providers) != 1 {
		t.Fatalf("unexpected providers: %#v %v", providers, err)
	}
	models, err := svc.ListModels(provider.ID)
	if err != nil || len(models) != 1 {
		t.Fatalf("unexpected models: %#v %v", models, err)
	}

	if err := svc.SetProviderEnabled(provider.ID, false); err != nil {
		t.Fatal(err)
	}
	reloaded, err := repo.GetProvider(provider.ID)
	if err != nil {
		t.Fatal(err)
	}
	if reloaded.Enabled {
		t.Fatal("provider should be disabled")
	}
	if err := svc.SetProviderEnabled(provider.ID, true); err != nil {
		t.Fatal(err)
	}

	if err := svc.SetModelEnabled(model.ID, false); err != nil {
		t.Fatal(err)
	}
	models, err = svc.ListModels(provider.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(models) != 1 || models[0].Enabled {
		t.Fatalf("model should be disabled: %#v", models)
	}

	if err := svc.DeleteProviderKey(provider.ID); err != nil {
		t.Fatalf("delete provider key: %v", err)
	}
	if err := svc.DeleteProviderKey("missing"); err == nil {
		t.Fatal("expected error deleting a key for a missing provider")
	}
}

func TestBackgroundServiceGetAndCancel(t *testing.T) {
	db, err := store.Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if err := store.Migrate(db); err != nil {
		t.Fatal(err)
	}
	service := NewBackgroundService(store.NewSettingsRepo(db), t.TempDir())

	state, err := service.GetBackground()
	if err != nil || state.Path != "" {
		t.Fatalf("unexpected default background: %#v %v", state, err)
	}

	service.openImage = func() (string, error) { return "  ", nil }
	state, err = service.PickBackground()
	if err != nil || state.Path != "" {
		t.Fatalf("cancelled pick should keep the background: %#v %v", state, err)
	}
}

func TestConversationServicePickWorkspace(t *testing.T) {
	svc, _, _, _, _ := newTestConversationService(t)
	svc.openDirectory = func() (string, error) { return "/tmp/ws", nil }
	path, err := svc.PickWorkspace()
	if err != nil || path != "/tmp/ws" {
		t.Fatalf("unexpected workspace: %q %v", path, err)
	}

	svc.openDirectory = func() (string, error) { return "", errors.New("boom") }
	if _, err := svc.PickWorkspace(); err == nil {
		t.Fatal("expected dialog error")
	}
}

func TestExportDataCancelAndDialogError(t *testing.T) {
	service, _ := newDataServiceForTest(t)

	service.chooseSave = func(string) (string, error) { return "", nil }
	destination, err := service.ExportData()
	if err != nil || destination != "" {
		t.Fatalf("cancelled export should be a no-op: %q %v", destination, err)
	}

	service.chooseSave = func(string) (string, error) {
		return "", errors.New("boom")
	}
	if _, err := service.ExportData(); err == nil {
		t.Fatal("expected dialog error")
	}
}

func TestProviderServiceCreateVariants(t *testing.T) {
	svc, _, _, _ := newTestProviderService(t)

	preset, err := svc.CreateProvider(ProviderInput{
		Name: "Preset DeepSeek", PresetKey: "deepseek",
	})
	if err != nil {
		t.Fatal(err)
	}
	if preset.Kind != "preset" || preset.ProviderKey == "" ||
		preset.BaseURL == "" || preset.APIType == "" || preset.EnvVar == "" {
		t.Fatalf("preset fields not filled: %#v", preset)
	}

	custom, err := svc.CreateProvider(ProviderInput{Name: "My Custom"})
	if err != nil {
		t.Fatal(err)
	}
	if custom.Kind != "custom" || custom.ProviderKey == "" ||
		custom.EnvVar == "" || custom.CompatJSON != "{}" {
		t.Fatalf("custom defaults missing: %#v", custom)
	}

	if _, err := svc.CreateProvider(ProviderInput{
		Name: "duplicate", PresetKey: "deepseek",
	}); err == nil {
		t.Fatal("expected duplicate preset error")
	}
	if _, err := svc.CreateProvider(ProviderInput{}); err == nil {
		t.Fatal("expected provider name error")
	}

	if err := svc.RefreshModelsConfig(); err != nil {
		t.Fatalf("refresh models config: %v", err)
	}
}

func TestExportDestinationsFail(t *testing.T) {
	service, dirs := newDataServiceForTest(t)
	outDir := filepath.Join(dirs.Root, "out")
	if err := os.MkdirAll(outDir, 0o700); err != nil {
		t.Fatal(err)
	}

	service.chooseSave = func(string) (string, error) { return outDir, nil }
	if _, err := service.ExportData(); err == nil {
		t.Fatal("expected create error for a directory destination")
	}
	if _, err := service.ExportDiagnostics(); err == nil {
		t.Fatal("expected create error for a directory destination")
	}

	service.chooseSave = func(string) (string, error) { return "", nil }
	if destination, err := service.ExportDiagnostics(); err != nil || destination != "" {
		t.Fatalf("cancelled diagnostics export: %q %v", destination, err)
	}
}

func TestAddPresetValidation(t *testing.T) {
	svc, _, _, _ := newTestProviderService(t)
	if _, err := svc.AddPreset("no-such-preset"); err == nil {
		t.Fatal("expected unknown preset error")
	}
	if _, err := svc.AddPreset("custom"); err == nil {
		t.Fatal("expected custom preset error")
	}
}

func TestDeleteProviderInUse(t *testing.T) {
	svc, repo, settings, db := newTestProviderService(t)
	provider, err := repo.CreateProvider(store.Provider{
		Kind: "preset", PresetKey: "deepseek", ProviderKey: "deepseek",
		Name: "DeepSeek", BaseURL: "https://api.deepseek.com",
		APIType: "openai-completions", EnvVar: "DEEPSEEK_API_KEY", Enabled: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	model, err := repo.UpsertModel(store.Model{
		ProviderID: provider.ID, ModelKey: "deepseek-chat",
		DisplayName: "DeepSeek Chat", ContextWindow: 128000,
		MaxTokens: 8192, InputModalities: `["text"]`, Enabled: true,
	})
	if err != nil {
		t.Fatal(err)
	}

	agents := store.NewAgentRepo(db)
	agent, err := agents.Create(store.Agent{
		Name: "member", ModelID: model.ID, Enabled: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := svc.DeleteProvider(provider.ID); err == nil ||
		!strings.Contains(err.Error(), "agents") {
		t.Fatalf("expected agent reference error, got %v", err)
	}
	if err := agents.Delete(agent.ID); err != nil {
		t.Fatal(err)
	}

	if err := settings.Set("leadModelId", model.ID); err != nil {
		t.Fatal(err)
	}
	if err := svc.DeleteProvider(provider.ID); err == nil ||
		!strings.Contains(err.Error(), "lead") {
		t.Fatalf("expected lead model error, got %v", err)
	}
	if err := settings.Set("leadModelId", ""); err != nil {
		t.Fatal(err)
	}
	if err := svc.DeleteProvider(provider.ID); err != nil {
		t.Fatalf("delete provider: %v", err)
	}
}

func TestSetLeadModelValidation(t *testing.T) {
	_, repo, settingsRepo, _ := newTestProviderService(t)
	settings := NewSettingsService(settingsRepo, repo, t.TempDir())

	provider, err := repo.CreateProvider(store.Provider{
		Kind: "preset", PresetKey: "deepseek", ProviderKey: "deepseek",
		Name: "DeepSeek", BaseURL: "https://api.deepseek.com",
		APIType: "openai-completions", EnvVar: "DEEPSEEK_API_KEY", Enabled: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	model, err := repo.UpsertModel(store.Model{
		ProviderID: provider.ID, ModelKey: "deepseek-chat",
		DisplayName: "DeepSeek Chat", ContextWindow: 128000,
		MaxTokens: 8192, InputModalities: `["text"]`, Enabled: true,
	})
	if err != nil {
		t.Fatal(err)
	}

	if err := settings.SetLeadModel(model.ID); err != nil {
		t.Fatal(err)
	}
	if err := settings.SetLeadModel("missing"); err == nil {
		t.Fatal("expected missing model error")
	}
	if err := repo.SetModelEnabled(model.ID, false); err != nil {
		t.Fatal(err)
	}
	if err := settings.SetLeadModel(model.ID); err == nil {
		t.Fatal("expected disabled model error")
	}
	if err := repo.SetModelEnabled(model.ID, true); err != nil {
		t.Fatal(err)
	}
	provider.Enabled = false
	if err := repo.UpdateProvider(provider); err != nil {
		t.Fatal(err)
	}
	if err := settings.SetLeadModel(model.ID); err == nil {
		t.Fatal("expected disabled provider error")
	}
	if err := settings.SetLeadModel(""); err != nil {
		t.Fatalf("clear lead model: %v", err)
	}
}
