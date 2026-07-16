package main

import (
	"os"
	"strings"
	"testing"
)

func TestREADMEStatesTheImplementedContract(t *testing.T) {
	readme, err := os.ReadFile("README.md")
	if err != nil {
		t.Fatal(err)
	}
	text := string(readme)

	for _, required := range []string{
		"go run . --http",
		"canonical item route is `/api/tasks/{id}`",
		"is not part of this contract",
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

	if strings.Contains(text, "# High-Performance Task Manager CLI") {
		t.Fatal("README retains the unsupported high-performance title")
	}
}

func TestGitignoreDoesNotImplyFilePersistence(t *testing.T) {
	gitignore, err := os.ReadFile(".gitignore")
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(gitignore), "tasks.json") {
		t.Fatal(".gitignore still implies a file-backed task store")
	}
}

// The README banner is part of the presentation contract: it must be an SVG
// that the README actually references, so a rename cannot leave a broken image.
func TestREADMEBannerIsPresentAndReferenced(t *testing.T) {
	readme, err := os.ReadFile("README.md")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(readme), "assets/banner.svg") {
		t.Fatal("README does not reference assets/banner.svg")
	}

	asset, err := os.ReadFile("assets/banner.svg")
	if err != nil {
		t.Fatal(err)
	}
	text := string(asset)
	if !strings.Contains(text, "<svg") || !strings.Contains(text, "</svg>") {
		t.Fatal("assets/banner.svg is not a complete SVG document")
	}
}
