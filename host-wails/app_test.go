package hostwails

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestLoadMockPlugins(t *testing.T) {
	app := NewApp(filepath.Join("mock", "plugins.json"))
	plugins, err := app.LoadMockPlugins()
	if err != nil {
		t.Fatalf("LoadMockPlugins() error = %v", err)
	}

	if len(plugins) != 2 {
		t.Fatalf("expected 2 plugins, got %d", len(plugins))
	}

	if plugins[0].ID != "core-csv-merge-v1" {
		t.Fatalf("unexpected first plugin id: %s", plugins[0].ID)
	}
}

func TestRenderSidebarIncludesHTMXBindings(t *testing.T) {
	app := NewApp(filepath.Join("mock", "plugins.json"))
	html, err := app.RenderSidebar()
	if err != nil {
		t.Fatalf("RenderSidebar() error = %v", err)
	}

	checks := []string{
		`hx-get="/workspace/core-csv-merge-v1"`,
		`hx-target="#workspace"`,
		"Secure PDF Combiner",
	}

	for _, check := range checks {
		if !strings.Contains(html, check) {
			t.Fatalf("sidebar html missing %q", check)
		}
	}
}
