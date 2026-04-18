package main

import (
	"strings"
	"testing"
)

func TestWorkspaceHTMLEscapesPluginID(t *testing.T) {
	html := workspaceHTML(`<img src=x onerror=alert(1)>`)

	if strings.Contains(html, `<img src=x onerror=alert(1)>`) {
		t.Fatalf("workspaceHTML should escape plugin id")
	}

	if !strings.Contains(html, "&lt;img src=x onerror=alert(1)&gt;") {
		t.Fatalf("workspaceHTML should contain escaped plugin id")
	}
}
