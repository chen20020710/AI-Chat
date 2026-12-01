package service

import (
	"context"
	"fmt"
	"regexp"
	"strings"
	"testing"

	"ai-chat-server/internal/model"
	"ai-chat-server/internal/repository"
	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
)

func newToolRepositoryForTest(t *testing.T) *repository.ToolRepository {
	t.Helper()
	dsn := fmt.Sprintf("file:tool_runtime_%s?mode=memory&cache=shared", model.NewID())
	db, err := gorm.Open(sqlite.Open(dsn), &gorm.Config{})
	if err != nil {
		t.Fatalf("open test database: %v", err)
	}
	if err = db.AutoMigrate(&model.ToolPlugin{}); err != nil {
		t.Fatalf("migrate tool table: %v", err)
	}
	sqlDB, err := db.DB()
	if err != nil {
		t.Fatalf("get test database: %v", err)
	}
	t.Cleanup(func() { _ = sqlDB.Close() })
	return repository.NewToolRepository(db)
}

func buildToolsetForTest(t *testing.T, plugins ...model.ToolPlugin) Toolset {
	t.Helper()
	repo := newToolRepositoryForTest(t)
	ids := make([]string, 0, len(plugins))
	for i := range plugins {
		plugin := plugins[i]
		enabled := plugin.Enabled
		if err := repo.Create(context.Background(), &plugin); err != nil {
			t.Fatalf("create tool fixture: %v", err)
		}
		if !enabled {
			plugin.Enabled = false
			if err := repo.Update(context.Background(), &plugin); err != nil {
				t.Fatalf("disable tool fixture: %v", err)
			}
		}
		ids = append(ids, plugin.ID)
	}
	set, err := NewToolRuntime(repo).Build(context.Background(), ids)
	if err != nil {
		t.Fatalf("build toolset: %v", err)
	}
	t.Cleanup(func() { _ = set.Close() })
	return set
}

func declarationBySuffix(t *testing.T, set Toolset, suffix string) string {
	t.Helper()
	for _, declaration := range set.Declarations() {
		if strings.HasSuffix(declaration.Function.Name, suffix) {
			return declaration.Function.Name
		}
	}
	t.Fatalf("declaration with suffix %q not found", suffix)
	return ""
}

func TestToolRuntimeBuildIsolatesBadAndDisabledTools(t *testing.T) {
	valid := model.ToolPlugin{
		Name: "时钟 tool!", Type: "function", Enabled: true,
		Config: map[string]any{
			"handler":          "current_time",
			"parametersSchema": map[string]any{"type": "object"},
		},
	}
	legacy := model.ToolPlugin{
		Name: "legacy", Type: "function", Enabled: true,
		Config: map[string]any{"test": true, "version": "v1"},
	}
	disabled := model.ToolPlugin{
		Name: "disabled", Type: "unknown", Enabled: false, Config: map[string]any{},
	}
	set := buildToolsetForTest(t, valid, legacy, disabled)
	defer set.Close()

	declarations := set.Declarations()
	if len(declarations) != 1 {
		t.Fatalf("expected one declaration, got %d", len(declarations))
	}
	name := declarations[0].Function.Name
	if len(name) > maxToolNameLength || !regexp.MustCompile(`^[A-Za-z0-9_-]+$`).MatchString(name) {
		t.Fatalf("invalid model tool name %q", name)
	}
	if name != "tool" {
		t.Fatalf("expected sanitized stable fallback name, got %q", name)
	}
	if len(set.Unavailable()) != 1 || !strings.Contains(set.Unavailable()[0].Reason, "handler") {
		t.Fatalf("expected legacy tool to be unavailable, got %#v", set.Unavailable())
	}
}

func TestToolRuntimeNameMappingIsStableAndCollisionSafe(t *testing.T) {
	config := map[string]any{
		"handler": "current_time", "parametersSchema": map[string]any{"type": "object"},
	}
	first := model.ToolPlugin{Name: "same name", Type: "function", Enabled: true, Config: config}
	second := model.ToolPlugin{Name: "same.name", Type: "function", Enabled: true, Config: config}
	set := buildToolsetForTest(t, first, second)
	declarations := set.Declarations()
	if len(declarations) != 2 {
		t.Fatalf("expected two declarations, got %d", len(declarations))
	}
	if declarations[0].Function.Name == declarations[1].Function.Name {
		t.Fatalf("tool names collide: %q", declarations[0].Function.Name)
	}
	// Independently verify allocator determinism for identical names.
	allocatorOne := newToolNameAllocator()
	allocatorTwo := newToolNameAllocator()
	for i, key := range []string{"a", "b"} {
		left, err := allocatorOne.allocate("same.name", key)
		if err != nil {
			t.Fatal(err)
		}
		right, err := allocatorTwo.allocate("same.name", key)
		if err != nil || left != right {
			t.Fatalf("unstable mapping at %d: %q / %q (%v)", i, left, right, err)
		}
	}
}

func TestToolRuntimeEmptyBuildDoesNotRequireRepository(t *testing.T) {
	set, err := NewToolRuntime(nil).Build(context.Background(), nil)
	if err != nil {
		t.Fatalf("empty build failed: %v", err)
	}
	if len(set.Declarations()) != 0 || len(set.Unavailable()) != 0 {
		t.Fatalf("expected empty toolset")
	}
	if err = set.Close(); err != nil {
		t.Fatalf("close empty toolset: %v", err)
	}
}

func TestParametersSchemaRejectsExternalReferences(t *testing.T) {
	_, _, err := compileParametersSchema(map[string]any{
		"type": "object",
		"$ref": "https://example.com/private-schema.json",
	})
	if err == nil {
		t.Fatal("expected external schema reference to be rejected")
	}
}
