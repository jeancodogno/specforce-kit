package constitution

import (
	"bufio"
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"

	"gopkg.in/yaml.v3"
)

const frontmatterDelimiter = "---"

// notApplicableStatus is the frontmatter status value marking a document as not applicable.
const notApplicableStatus = "not_applicable"

// ArtifactStatus represents the presence and description of a single constitution document.
type ArtifactStatus struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	Path        string `json:"path"`
	Exists      bool   `json:"exists"`
	// NotApplicable is true when the document is a stub with a non-empty reason.
	NotApplicable bool `json:"not_applicable"`
	// Reason explains why the document is not applicable; only set when NotApplicable is true.
	Reason string `json:"reason,omitempty"`
}

// ConstitutionStatus represents the overall completion state of the project's documentation.
type ConstitutionStatus struct {
	Artifacts []ArtifactStatus `json:"artifacts"`
	Modules   []string         `json:"modules"`
	Progress  int              `json:"progress"`
	Total     int              `json:"total"`
	Found     int              `json:"found"`
	// NotApplicable counts the artifacts that are explained not-applicable stubs.
	NotApplicable int `json:"not_applicable"`
}

// GetStatus checks the filesystem for the required artifacts from the registry and returns a progress summary.
func GetStatus(ctx context.Context, projectRoot string, registry *Registry) (ConstitutionStatus, error) {
	artifacts := registry.List()

	// Filter for standard core artifacts (exclude module as it is a generic template)
	coreArtifacts := make([]Artifact, 0)
	for _, art := range artifacts {
		if art.Slug == "module" {
			continue
		}
		coreArtifacts = append(coreArtifacts, art)
	}

	status := ConstitutionStatus{
		Artifacts: make([]ArtifactStatus, len(coreArtifacts)),
		Total:     len(coreArtifacts),
		Modules:   []string{},
	}

	for i, art := range coreArtifacts {
		if err := ctx.Err(); err != nil {
			return status, err
		}
		fullPath := filepath.Join(projectRoot, art.Path)
		exists := false
		notApplicable := false
		reason := ""
		if _, err := os.Stat(fullPath); err == nil {
			exists = true
			status.Found++
			notApplicable, reason = readApplicability(fullPath)
			if notApplicable {
				status.NotApplicable++
			}
		}

		status.Artifacts[i] = ArtifactStatus{
			Name:          art.Name,
			Description:   art.Description,
			Path:          art.Path,
			Exists:        exists,
			NotApplicable: notApplicable,
			Reason:        reason,
		}
	}

	// Scan for module manifests in .specforce/docs/modules/
	modulesDir := filepath.Join(projectRoot, ".specforce", "docs", "modules")
	if entries, err := os.ReadDir(modulesDir); err == nil {
		for _, entry := range entries {
			if !entry.IsDir() && strings.HasSuffix(entry.Name(), ".md") {
				slug := strings.TrimSuffix(entry.Name(), ".md")
				status.Modules = append(status.Modules, slug)
			}
		}
	}

	if status.Total > 0 {
		status.Progress = (status.Found * 100) / status.Total
	}

	return status, nil
}

// readApplicability reports whether the file starts with a YAML frontmatter block
// declaring `status: not_applicable` with a non-empty `reason`. Only the leading
// frontmatter block is read. Any other or absent frontmatter yields (false, "").
func readApplicability(path string) (bool, string) {
	f, err := os.Open(path)
	if err != nil {
		return false, ""
	}
	defer func() {
		_ = f.Close()
	}()

	reader := bufio.NewReader(f)
	first, err := readFrontmatterLine(reader)
	if err != nil || strings.TrimPrefix(first, "\ufeff") != frontmatterDelimiter {
		return false, ""
	}

	var block strings.Builder
	closed := false
	for {
		line, err := readFrontmatterLine(reader)
		if err != nil {
			return false, ""
		}
		if line == frontmatterDelimiter {
			closed = true
			break
		}
		block.WriteString(line)
		block.WriteString("\n")
	}
	if !closed {
		return false, ""
	}

	var meta struct {
		Status string `yaml:"status"`
		Reason string `yaml:"reason"`
	}
	if err := yaml.Unmarshal([]byte(block.String()), &meta); err != nil {
		return false, ""
	}

	reason := strings.TrimSpace(meta.Reason)
	if strings.TrimSpace(meta.Status) != notApplicableStatus || reason == "" {
		return false, ""
	}
	return true, reason
}

// readFrontmatterLine reads one line of any length and strips trailing spaces, tabs and CR.
// A final line without a newline is returned; io.EOF only surfaces when nothing was read.
func readFrontmatterLine(r *bufio.Reader) (string, error) {
	line, err := r.ReadString('\n')
	if err != nil && (!errors.Is(err, io.EOF) || line == "") {
		return "", err
	}
	return strings.TrimRight(line, " \t\r\n"), nil
}
