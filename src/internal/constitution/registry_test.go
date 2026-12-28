package constitution

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"
)

func TestNewRegistry(t *testing.T) {
	// The artifacts are in src/internal/agent/artifacts/constitution/
	// We are in src/internal/constitution/
	artifactsRoot := "../../internal/agent/artifacts/constitution"
	artifactsFS := os.DirFS(artifactsRoot)

	registry, err := NewRegistry(artifactsFS)
	if err != nil {
		t.Fatalf("Failed to create registry: %v", err)
	}

	artifacts := registry.List()
	if len(artifacts) < 6 {
		t.Errorf("Expected at least 6 artifacts, got %d", len(artifacts))
	}

	// Verify Architecture artifact
	arch, ok := registry.Get("architecture")
	if !ok {
		t.Fatal("Architecture artifact not found")
	}

	if arch.Description == "" {
		t.Error("Architecture description should not be empty")
	}
	if arch.Instruction == "" {
		t.Error("Architecture instruction should not be empty")
	}
	if arch.Template == "" {
		t.Error("Architecture template should not be empty")
	}
	if arch.Name != "architecture" {
		t.Errorf("Expected architecture, got %s", arch.Name)
	}
	if want := filepath.FromSlash(".specforce/docs/architecture.md"); arch.Path != want {
		t.Errorf("Expected %s, got %s", want, arch.Path)
	}
}

func TestNewRegistry_IndexSpecialCase(t *testing.T) {
	mockFS := fstest.MapFS{
		"index.yaml": &fstest.MapFile{
			Data: []byte("description: Index Description\ninstruction: Index Instruction\ntemplate: Index Template"),
		},
	}

	reg, err := NewRegistry(mockFS)
	if err != nil {
		t.Fatalf("Failed to create registry with mock FS: %v", err)
	}

	idx, ok := reg.Get("index")
	if !ok {
		t.Fatal("Index artifact not found")
	}

	if idx.Name != "index" {
		t.Errorf("Expected index, got %s", idx.Name)
	}
	if want := filepath.FromSlash(".specforce/docs/_index.md"); idx.Path != want {
		t.Errorf("Expected %s, got %s", want, idx.Path)
	}
}

func TestNewRegistry_LeadingUnderscoreSpecialCase(t *testing.T) {
	mockFS := fstest.MapFS{
		"_index.yaml": &fstest.MapFile{
			Data: []byte("description: Index Description\ninstruction: Index Instruction\ntemplate: Index Template"),
		},
	}

	reg, err := NewRegistry(mockFS)
	if err != nil {
		t.Fatalf("Failed to create registry with mock FS: %v", err)
	}

	idx, ok := reg.Get("index")
	if !ok {
		// If it's stored as _index, this will fail
		t.Fatal("Index artifact not found by 'index' slug")
	}

	if idx.Name != "index" {
		t.Errorf("Expected name 'index', got %s", idx.Name)
	}
	if want := filepath.FromSlash(".specforce/docs/_index.md"); idx.Path != want {
		t.Errorf("Expected path %s, got %s", want, idx.Path)
	}
}

func TestNewRegistry_PathOverride(t *testing.T) {
	mockFS := fstest.MapFS{
		"custom.yaml": &fstest.MapFile{
			Data: []byte("description: Custom Description\ninstruction: Custom Instruction\ntemplate: Custom Template\npath: .specforce/custom/PATH.md"),
		},
	}

	reg, err := NewRegistry(mockFS)
	if err != nil {
		t.Fatalf("Failed to create registry with mock FS: %v", err)
	}

	custom, ok := reg.Get("custom")
	if !ok {
		t.Fatal("Custom artifact not found")
	}

	if custom.Path != ".specforce/custom/PATH.md" {
		t.Errorf("Expected path .specforce/custom/PATH.md, got %s", custom.Path)
	}
}

// blueprintCommonMarkers are phrases every core blueprint instruction must carry.
var blueprintCommonMarkers = []string{
	"## Scan Checklist",
	"Never invent",
	"## Open Decisions",
	"Anti-generic writing",
	"status: not_applicable",
	"decision filter",
	"not this",
	"one owning document",
	"not built yet",
}

// blueprintOptInMarkers are phrases the blueprints with an opt-in generic block must carry.
var blueprintOptInMarkers = []string{"opt-in", "once", "do not include"}

// blueprintBannedPhrases must not appear in any core blueprint instruction or template.
var blueprintBannedPhrases = []string{
	"concrete project decisions",
	"Vue 3",
	"PHP",
	"Industrial Mission Control",
	"Editorial Luxury",
	"Quiet Utility",
	"API Gateway",
}

var blueprintChecklistItems = map[string][]string{
	"principles":   {"README", "user roles", "feature flags"},
	"architecture": {"layering", "dependency direction", "persistence", "entry points"},
	"ui-ux":        {"drawer", "modal", "toast", "skeleton", "empty state", "pagination", "icon library"},
	"security":     {"auth mechanism", "permission checks", "secret loading", "sensitive data", "input validation"},
	"engineering":  {"lint config", "test layout", "naming", "error-handling", "CI files"},
	"governance":   {"CONTRIBUTING", "release workflows", "branch protection", "CODEOWNERS"},
}

func TestBlueprintContent(t *testing.T) {
	registry, err := NewRegistry(os.DirFS("../../internal/agent/artifacts/constitution"))
	if err != nil {
		t.Fatalf("Failed to create registry: %v", err)
	}
	for _, slug := range []string{"principles", "architecture", "ui-ux", "security", "engineering", "governance"} {
		t.Run(slug, func(t *testing.T) {
			art, ok := registry.Get(slug)
			if !ok {
				t.Fatalf("artifact %s not found", slug)
			}
			assertContainsAll(t, "instruction", art.Instruction, blueprintCommonMarkers)
			assertContainsAll(t, "instruction", art.Instruction, blueprintChecklistItems[slug])
			assertContainsNone(t, art.Instruction+"\n"+art.Template, blueprintBannedPhrases)
			switch slug {
			case "ui-ux":
				assertUIUXBlueprint(t, art.Instruction, art.Template)
			case "engineering", "security", "governance":
				assertContainsAll(t, "instruction", art.Instruction, blueprintOptInMarkers)
			}
			if slug == "engineering" {
				assertContainsNone(t, art.Template, []string{"AI Coding Constraints"})
				assertContainsNone(t, art.Instruction, []string{"Record what the config enforces"})
				assertContainsAll(t, "instruction", art.Instruction, []string{"quality gates", "binding", "suppression", "approval", "never copy"})
			}
			if slug == "architecture" {
				assertContainsAll(t, "template", art.Template, []string{"## Boundaries & Dependency Rules"})
				assertContainsNone(t, art.Template, []string{"## Directory Structure", "## Directory & Naming Standards"})
			}
		})
	}
}

func TestModuleBlueprintLean(t *testing.T) {
	registry, err := NewRegistry(os.DirFS("../../internal/agent/artifacts/constitution"))
	if err != nil {
		t.Fatalf("Failed to create registry: %v", err)
	}
	mod, ok := registry.Get("module")
	if !ok {
		t.Fatal("module artifact not found")
	}
	assertContainsAll(t, "instruction", mod.Instruction, []string{"decision filter", "not this", "Why:", "legacy", "~80", "one owning document", "not built yet"})
	assertContainsAll(t, "template", mod.Template, []string{"prefix:", "[BR-{{MODULE_PREFIX}}-01]", "Why:"})
	assertInOrder(t, mod.Template, []string{"## 1. Scope", "## 2. Invariants", "## 3. Contracts", "## 4. Decisions", "## 5. Pitfalls"})
	assertContainsNone(t, mod.Instruction+"\n"+mod.Template, []string{"GIVEN", "Canonical Requirements"})
	assertContainsNone(t, mod.Template, []string{"[US-"})
}

func assertUIUXBlueprint(t *testing.T, instruction, template string) {
	t.Helper()
	assertContainsAll(t, "instruction", instruction, []string{"gradient", "emoji", "seamless", "WCAG AA", "signature decision", "never replace",
		"screen names", "menu items", "routes", "utility class", "only as tokens", "never copied into the document", "bottom tab bar"})
	assertContainsAll(t, "instruction", instruction, []string{"reference tokens and rules by name", "never repeats color values", "no example prompts"})
	assertContainsAll(t, "template", template, []string{
		"version: alpha", "surface:", "omitted:", "colors:", "typography:", "rounded:", "spacing:", "motion:", "components:",
	})
	assertInOrder(t, template, []string{
		"## Overview", "## Colors", "## Typography", "## Layout", "## Elevation & Depth", "## Shapes",
		"## Motion", "## Voice & Content Strategy", "## Components", "## Do's and Don'ts",
		"## Interaction Patterns", "## Anti-Generic Rules", "## Agent Prompt Guide",
	})
}

func assertContainsAll(t *testing.T, field, text string, want []string) {
	t.Helper()
	for _, w := range want {
		if !strings.Contains(text, w) {
			t.Errorf("%s missing %q", field, w)
		}
	}
}

func assertContainsNone(t *testing.T, text string, banned []string) {
	t.Helper()
	for _, b := range banned {
		if strings.Contains(text, b) {
			t.Errorf("banned phrase present: %q", b)
		}
	}
}

func assertInOrder(t *testing.T, text string, headings []string) {
	t.Helper()
	pos := 0
	for _, h := range headings {
		idx := strings.Index(text[pos:], h)
		if idx < 0 {
			t.Errorf("heading %q missing or out of order", h)
			return
		}
		pos += idx + len(h)
	}
}
