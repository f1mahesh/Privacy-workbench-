package hostwails

import (
	"bytes"
	_ "embed"
	"encoding/json"
	"fmt"
	"html/template"
	"os"
)

//go:embed templates/sidebar.html
var sidebarTemplate string

type Plugin struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
}

type App struct {
	pluginsPath string
}

func NewApp(pluginsPath string) *App {
	return &App{pluginsPath: pluginsPath}
}

func (a *App) LoadMockPlugins() ([]Plugin, error) {
	data, err := os.ReadFile(a.pluginsPath)
	if err != nil {
		return nil, fmt.Errorf("read plugins file: %w", err)
	}

	var plugins []Plugin
	if err := json.Unmarshal(data, &plugins); err != nil {
		return nil, fmt.Errorf("decode plugins file: %w", err)
	}

	for i, p := range plugins {
		if p.ID == "" || p.Name == "" {
			return nil, fmt.Errorf("invalid plugin at index %d: id and name are required", i)
		}
	}

	return plugins, nil
}

func (a *App) RenderSidebar() (string, error) {
	plugins, err := a.LoadMockPlugins()
	if err != nil {
		return "", err
	}

	tpl, err := template.New("sidebar").Parse(sidebarTemplate)
	if err != nil {
		return "", fmt.Errorf("parse sidebar template: %w", err)
	}

	var out bytes.Buffer
	if err := tpl.Execute(&out, plugins); err != nil {
		return "", fmt.Errorf("render sidebar template: %w", err)
	}

	return out.String(), nil
}
