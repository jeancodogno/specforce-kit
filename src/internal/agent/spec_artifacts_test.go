package agent

import (
	"io/fs"
	"strings"
	"testing"

	"github.com/jeancodogno/specforce-kit/src/internal/spec"
)

type specWritingPrecisionCase struct {
	artifact string
	expected []string
}

func specWritingPrecisionCases() []specWritingPrecisionCase {
	return []specWritingPrecisionCase{
		{
			artifact: "requirements",
			expected: []string{
				"Writing Precision",
				"active voice",
				"<= 25 words",
				"without synonyms",
				"vague or unverifiable terms",
				"regardless of the specification's language",
				"closed English vocabulary",
			},
		},
		{
			artifact: "design",
			expected: []string{
				"Writing Precision",
				"active voice",
				"<= 25 words",
				"requirements.md",
				"without synonyms",
				"vague qualifiers",
				"regardless of the specification's language",
				"Zero Philosophy",
				"Conditional Omission",
			},
		},
		{
			artifact: "tasks",
			expected: []string{
				"Writing Precision",
				"imperative mood",
				"one action per instruction",
				"<= 20 words",
				"consistent with upstream artifacts",
				"vague terms",
				"regardless of the specification's language",
				"### Phase {N}:",
				"T{Phase}.{Task}:",
			},
		},
	}
}

func TestSpecArtifactsWritingPrecision(t *testing.T) {
	artifactsFS, err := GetArtifactsFS()
	if err != nil {
		t.Fatalf("GetArtifactsFS failed: %v", err)
	}

	specFS, err := fs.Sub(artifactsFS, "spec")
	if err != nil {
		t.Fatalf("fs.Sub(spec) failed: %v", err)
	}

	registry, err := spec.NewRegistry(specFS)
	if err != nil {
		t.Fatalf("spec.NewRegistry failed: %v", err)
	}

	for _, tc := range specWritingPrecisionCases() {
		t.Run(tc.artifact, func(t *testing.T) {
			art, ok := registry.Get(tc.artifact)
			if !ok {
				t.Fatalf("artifact %q not found in embedded registry", tc.artifact)
			}
			for _, snippet := range tc.expected {
				if !strings.Contains(art.Instruction, snippet) {
					t.Errorf("artifact %q instruction missing expected snippet %q", tc.artifact, snippet)
				}
			}
		})
	}
}
