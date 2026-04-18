package main

import (
	"fmt"
	"html/template"
	"log"
	"net/http"
	"path/filepath"

	hostwails "github.com/f1mahesh/privacy-workbench/host-wails"
)

func main() {
	pluginsPath := filepath.Join("host-wails", "mock", "plugins.json")
	app := hostwails.NewApp(pluginsPath)

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		sidebar, err := app.RenderSidebar()
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		fmt.Fprintf(w, `<!doctype html>
<html>
<head>
  <meta charset="utf-8" />
  <meta name="viewport" content="width=device-width, initial-scale=1" />
</head>
<body class="font-sans">
  <div class="flex" style="min-height: 100vh;">
    %s
    <main id="workspace" class="p-6">Select a plugin from the sidebar.</main>
  </div>
</body>
</html>`, sidebar)
	})

	http.HandleFunc("/workspace/", func(w http.ResponseWriter, r *http.Request) {
		id := r.URL.Path[len("/workspace/"):]
		fmt.Fprint(w, workspaceHTML(id))
	})

	log.Println("host prototype listening on :8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}

func workspaceHTML(id string) string {
	return fmt.Sprintf(
		"<section><h2>Plugin: %s</h2><p>Workspace prototype loaded.</p></section>",
		template.HTMLEscapeString(id),
	)
}
