package main

import (
	"os"
	"strings"
	"testing"
)

func TestREADMEStatesTheImplementedContract(t *testing.T) {
	text := readFile(t, "README.md")

	for _, required := range []string{
		"go install github.com/Sifr-Dev/lockstep@latest",
		"| `POST` | `/api/tasks` | 201 with `Location: /api/tasks/{id}` |",
		"| `GET` | `/api/tasks/{id}` | 200 |",
		"| `PATCH` | `/api/tasks/{id}` | 200 |",
		"| `DELETE` | `/api/tasks/{id}` | 204 |",
		`{"error":{"code":"task_not_found","message":"task not found"}}`,
		"## What is not implemented",
		"**In-memory only.**",
		"**No authentication or authorization.**",
		"**Same-origin by default.**",
		"64 KiB",
		"## License",
		"MIT",
	} {
		if !strings.Contains(text, required) {
			t.Fatalf("README does not state %q", required)
		}
	}

	if strings.Contains(text, "/api/tasks?id=") {
		t.Fatal("README documents the retired query-string PATCH form")
	}
}

func TestArabicREADMEStatesTheSameContract(t *testing.T) {
	text := readFile(t, "README.ar.md")

	for _, required := range []string{
		"| `GET` | `/api/tasks/{id}` | 200 |",
		"| `PATCH` | `/api/tasks/{id}` | 200 |",
		"| `DELETE` | `/api/tasks/{id}` | 204 |",
		"**في الذاكرة فقط.**",
		"**لا مصادقة ولا تخويل.**",
		"64 كيبيبايت",
		"docs/limits.md",
	} {
		if !strings.Contains(text, required) {
			t.Fatalf("README.ar.md does not state %q", required)
		}
	}

	if strings.Contains(text, "/api/tasks?id=") {
		t.Fatal("README.ar.md documents the retired query-string PATCH form")
	}
}

func TestGitignoreDoesNotImplyFilePersistence(t *testing.T) {
	gitignore := readFile(t, ".gitignore")
	if strings.Contains(gitignore, "tasks.json") {
		t.Fatal(".gitignore still implies a file-backed task store")
	}
}

// The README banner is part of the presentation contract: it must be an SVG
// that the README actually references, so a rename cannot leave a broken image.
func TestREADMEBannerIsPresentAndReferenced(t *testing.T) {
	readme := readFile(t, "README.md")
	if !strings.Contains(readme, "assets/banner.svg") {
		t.Fatal("README does not reference assets/banner.svg")
	}

	asset := readFile(t, "assets/banner.svg")
	if !strings.Contains(asset, "<svg") || !strings.Contains(asset, "</svg>") {
		t.Fatal("assets/banner.svg is not a complete SVG document")
	}
}

func readFile(t *testing.T, path string) string {
	t.Helper()

	contents, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(contents)
}
