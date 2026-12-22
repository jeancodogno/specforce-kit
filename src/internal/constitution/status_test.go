package constitution

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func getTestRegistry(t *testing.T) *Registry {
	// The artifacts are in src/internal/agent/artifacts/constitution/
	// We are in src/internal/constitution/
	artifactsRoot := "../../internal/agent/artifacts/constitution"
	artifactsFS := os.DirFS(artifactsRoot)

	registry, err := NewRegistry(artifactsFS)
	if err != nil {
		t.Fatalf("Failed to create registry for testing: %v", err)
	}
	return registry
}

func TestGetStatus(t *testing.T) {
	registry := getTestRegistry(t)

	// Create a temporary directory for tests
	tmpDir, err := os.MkdirTemp("", "specforce-test-*")
	if err != nil {
		t.Fatalf("failed to create temp dir: %v", err)
	}
	defer func() {
		_ = os.RemoveAll(tmpDir)
	}()

	t.Run("Empty directory", func(t *testing.T) {
		runEmptyDirTest(t, tmpDir, registry)
	})

	t.Run("All core files present", func(t *testing.T) {
		runAllFilesPresentTest(t, tmpDir, registry)
	})

	t.Run("Partially present", func(t *testing.T) {
		runPartiallyPresentTest(t, registry)
	})

	t.Run("Missing docs directory", func(t *testing.T) {
		runMissingDocsDirTest(t, registry)
	})
}

func runEmptyDirTest(t *testing.T, tmpDir string, registry *Registry) {
	status, err := GetStatus(context.Background(), tmpDir, registry)
	if err != nil {
		t.Fatalf("GetStatus failed: %v", err)
	}

	// (principles, architecture, ui-ux, security, engineering, governance)
	expectedTotal := 6
	if status.Total != expectedTotal {
		t.Errorf("expected %d artifacts, got %d", expectedTotal, status.Total)
	}
	if status.Found != 0 {
		t.Errorf("expected 0 found, got %d", status.Found)
	}
	if status.Progress != 0 {
		t.Errorf("expected 0%% progress, got %d%%", status.Progress)
	}
	for _, a := range status.Artifacts {
		if a.Exists {
			t.Errorf("artifact %s should not exist", a.Name)
		}
	}
}

func runAllFilesPresentTest(t *testing.T, tmpDir string, registry *Registry) {
	docsDir := filepath.Join(tmpDir, ".specforce", "docs")
	if err := os.MkdirAll(docsDir, 0755); err != nil {
		t.Fatalf("failed to create docs dir: %v", err)
	}

	// Create a dummy module
	modulesDir := filepath.Join(docsDir, "modules")
	if err := os.MkdirAll(modulesDir, 0755); err != nil {
		t.Fatalf("failed to create modules dir: %v", err)
	}
	if err := os.WriteFile(filepath.Join(modulesDir, "auth.md"), []byte("test"), 0644); err != nil {
		t.Fatalf("failed to write module file: %v", err)
	}

	artifacts := registry.List()
	coreCount := 0
	for _, art := range artifacts {
		if art.Slug == "module" {
			continue
		}
		coreCount++
		filePath := filepath.Join(tmpDir, art.Path)
		if err := os.MkdirAll(filepath.Dir(filePath), 0755); err != nil {
			t.Fatalf("failed to create dir for %s: %v", art.Name, err)
		}
		if err := os.WriteFile(filePath, []byte("test"), 0644); err != nil {
			t.Fatalf("failed to write test file %s: %v", art.Name, err)
		}
	}

	status, err := GetStatus(context.Background(), tmpDir, registry)
	if err != nil {
		t.Fatalf("GetStatus failed: %v", err)
	}

	if status.Found != coreCount {
		t.Errorf("expected %d found, got %d", coreCount, status.Found)
	}
	if status.Progress != 100 {
		t.Errorf("expected 100%% progress, got %d%%", status.Progress)
	}
	if len(status.Modules) != 1 || status.Modules[0] != "auth" {
		t.Errorf("expected module 'auth', got %v", status.Modules)
	}
}

func runPartiallyPresentTest(t *testing.T, registry *Registry) {
	partialTmpDir, err := os.MkdirTemp("", "specforce-test-partial-*")
	if err != nil {
		t.Fatalf("failed to create partial temp dir: %v", err)
	}
	defer func() {
		_ = os.RemoveAll(partialTmpDir)
	}()

	docsDir := filepath.Join(partialTmpDir, ".specforce", "docs")
	if err := os.MkdirAll(docsDir, 0755); err != nil {
		t.Fatalf("failed to create docs dir: %v", err)
	}

	artifacts := registry.List()
	coreArtifacts := make([]Artifact, 0)
	for _, art := range artifacts {
		if art.Slug != "module" {
			coreArtifacts = append(coreArtifacts, art)
		}
	}

	// Create only the first 2 core artifacts
	for i := 0; i < 2; i++ {
		filePath := filepath.Join(partialTmpDir, coreArtifacts[i].Path)
		if err := os.MkdirAll(filepath.Dir(filePath), 0755); err != nil {
			t.Fatalf("failed to create dir for partial test: %v", err)
		}
		if err := os.WriteFile(filePath, []byte("test"), 0644); err != nil {
			t.Fatalf("failed to write partial test file: %v", err)
		}
	}

	status, err := GetStatus(context.Background(), partialTmpDir, registry)
	if err != nil {
		t.Fatalf("GetStatus failed: %v", err)
	}

	if status.Found != 2 {
		t.Errorf("expected 2 found, got %d", status.Found)
	}
	// (2/7) * 100 = 28.57... -> 28
	expectedProgress := (2 * 100) / len(coreArtifacts)
	if status.Progress != expectedProgress {
		t.Errorf("expected %d%% progress, got %d%%", expectedProgress, status.Progress)
	}
	if len(status.Modules) != 0 {
		t.Errorf("expected 0 modules, got %d", len(status.Modules))
	}
}

func runMissingDocsDirTest(t *testing.T, registry *Registry) {
	status, err := GetStatus(context.Background(), "/non-existent-dir-12345", registry)
	if err != nil {
		t.Fatalf("GetStatus failed: %v", err)
	}
	if status.Found != 0 {
		t.Errorf("expected 0 found, got %d", status.Found)
	}
}

type applicabilityCase struct {
	name       string
	create     bool
	content    string
	wantExists bool
	wantNA     bool
	wantReason string
	wantCount  int
}

func applicabilityCases() []applicabilityCase {
	const reason = "Backend-only HTTP API; the project has no user interface."
	longReason := strings.Repeat("x", 100*1024)
	return []applicabilityCase{
		{
			name:       "valid stub",
			create:     true,
			content:    "---\nstatus: not_applicable\nreason: " + reason + "\n---\n\n# UI/UX\n\nNot applicable: " + reason + "\n",
			wantExists: true,
			wantNA:     true,
			wantReason: reason,
			wantCount:  1,
		},
		{
			name:       "stub without reason",
			create:     true,
			content:    "---\nstatus: not_applicable\n---\n\n# UI/UX\n",
			wantExists: true,
		},
		{
			name:       "stub with empty reason",
			create:     true,
			content:    "---\nstatus: not_applicable\nreason: \"  \"\n---\n\n# UI/UX\n",
			wantExists: true,
		},
		{
			name:       "normal file with other frontmatter",
			create:     true,
			content:    "---\nstatus: active\nreason: whatever\n---\n\n# UI/UX\n",
			wantExists: true,
		},
		{
			name:       "old-format file without frontmatter",
			create:     true,
			content:    "# UI/UX\n\nSome content.\n",
			wantExists: true,
		},
		{
			name:       "BOM-prefixed stub",
			create:     true,
			content:    "\ufeff---\nstatus: not_applicable\nreason: " + reason + "\n---\n\n# UI/UX\n",
			wantExists: true,
			wantNA:     true,
			wantReason: reason,
			wantCount:  1,
		},
		{
			name:       "stub with very long reason line",
			create:     true,
			content:    "---\nstatus: not_applicable\nreason: " + longReason + "\n---\n\n# UI/UX\n",
			wantExists: true,
			wantNA:     true,
			wantReason: longReason,
			wantCount:  1,
		},
		{name: "missing file"},
	}
}

func findArtifact(t *testing.T, registry *Registry, slug string) Artifact {
	t.Helper()
	for _, art := range registry.List() {
		if art.Slug == slug {
			return art
		}
	}
	t.Fatalf("%s artifact not found in registry", slug)
	return Artifact{}
}

func writeApplicabilityFixture(t *testing.T, root string, art Artifact, tc applicabilityCase) {
	t.Helper()
	if !tc.create {
		return
	}
	p := filepath.Join(root, art.Path)
	if err := os.MkdirAll(filepath.Dir(p), 0755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	if err := os.WriteFile(p, []byte(tc.content), 0644); err != nil {
		t.Fatalf("write: %v", err)
	}
}

func assertApplicability(t *testing.T, status ConstitutionStatus, name string, tc applicabilityCase) {
	t.Helper()
	var got *ArtifactStatus
	for i := range status.Artifacts {
		if status.Artifacts[i].Name == name {
			got = &status.Artifacts[i]
		}
	}
	if got == nil {
		t.Fatalf("artifact %s not in status", name)
	}
	if got.Exists != tc.wantExists {
		t.Errorf("Exists = %v, want %v", got.Exists, tc.wantExists)
	}
	if got.NotApplicable != tc.wantNA {
		t.Errorf("NotApplicable = %v, want %v", got.NotApplicable, tc.wantNA)
	}
	if got.Reason != tc.wantReason {
		t.Errorf("Reason = %q, want %q", got.Reason, tc.wantReason)
	}
	if status.NotApplicable != tc.wantCount {
		t.Errorf("status.NotApplicable = %d, want %d", status.NotApplicable, tc.wantCount)
	}
	wantFound := 0
	if tc.wantExists {
		wantFound = 1
	}
	if status.Found != wantFound {
		t.Errorf("Found = %d, want %d", status.Found, wantFound)
	}
}

func TestGetStatusNotApplicable(t *testing.T) {
	registry := getTestRegistry(t)
	uiUX := findArtifact(t, registry, "ui-ux")

	for _, tc := range applicabilityCases() {
		t.Run(tc.name, func(t *testing.T) {
			tmpDir := t.TempDir()
			writeApplicabilityFixture(t, tmpDir, uiUX, tc)

			status, err := GetStatus(context.Background(), tmpDir, registry)
			if err != nil {
				t.Fatalf("GetStatus failed: %v", err)
			}
			assertApplicability(t, status, uiUX.Name, tc)
		})
	}
}

func TestGetStatusRejectsPathOutsideRoot(t *testing.T) {
	parentDir := t.TempDir()
	projectRoot := filepath.Join(parentDir, "project")
	if err := os.MkdirAll(projectRoot, 0755); err != nil {
		t.Fatalf("mkdir project root: %v", err)
	}

	outsidePath := filepath.Join(parentDir, "outside.md")
	outsideContent := "---\nstatus: not_applicable\nreason: Outside project root\n---\n\n# Outside\n"
	if err := os.WriteFile(outsidePath, []byte(outsideContent), 0644); err != nil {
		t.Fatalf("write outside file: %v", err)
	}

	registry := &Registry{
		artifacts: map[string]Artifact{
			"escape": {
				Slug:        "escape",
				Name:        "escape",
				Description: "Artifact with path escaping project root",
				Path:        filepath.Join("..", "outside.md"),
			},
		},
	}

	status, err := GetStatus(context.Background(), projectRoot, registry)
	if err != nil {
		t.Fatalf("GetStatus failed: %v", err)
	}
	if status.Found != 0 {
		t.Errorf("Found = %d, want 0", status.Found)
	}
	if status.NotApplicable != 0 {
		t.Errorf("NotApplicable = %d, want 0", status.NotApplicable)
	}
	if len(status.Artifacts) != 1 {
		t.Fatalf("len(Artifacts) = %d, want 1", len(status.Artifacts))
	}
	art := status.Artifacts[0]
	if art.Exists {
		t.Errorf("Exists = true, want false")
	}
	if art.NotApplicable {
		t.Errorf("NotApplicable = true, want false")
	}
	if art.Reason != "" {
		t.Errorf("Reason = %q, want empty", art.Reason)
	}
}
