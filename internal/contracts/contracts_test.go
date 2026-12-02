package contracts

import (
	"os"
	"path/filepath"
	"testing"
)

func repoRoot(t *testing.T) string {
	t.Helper()
	return filepath.Join("..", "..")
}

func TestPinnedSourcesAndSHA256SUMSValid(t *testing.T) {
	errs := ValidateSourcesChecksums(repoRoot(t))
	if len(errs) != 0 {
		t.Fatalf("ValidateSourcesChecksums errors: %v", errs)
	}
}

func TestAllHubProfilesValidYAMLAndContractsExist(t *testing.T) {
	errs := ValidateProfiles(repoRoot(t))
	if len(errs) != 0 {
		t.Fatalf("ValidateProfiles errors: %v", errs)
	}
}

func TestSpecsTraceabilityAndGherkinFeaturesValid(t *testing.T) {
	errs := ValidateSpecs(repoRoot(t))
	if len(errs) != 0 {
		t.Fatalf("ValidateSpecs errors: %v", errs)
	}
}

func TestChecksumsMatchRealFilesAndDetectCorruption(t *testing.T) {
	root := repoRoot(t)
	sums, err := ComputeChecksumsMap(filepath.Join(root, "_sources"))
	if err != nil {
		t.Fatalf("ComputeChecksumsMap: %v", err)
	}
	if len(sums) != 8 {
		t.Fatalf("expected 8 source artifacts, got %d", len(sums))
	}
	formatted := FormatSHA256SUMS(sums)
	raw, err := os.ReadFile(filepath.Join(root, "_sources", "SHA256SUMS"))
	if err != nil {
		t.Fatalf("read SHA256SUMS: %v", err)
	}
	if formatted != string(raw) {
		t.Fatalf("SHA256SUMS drift detected:\ngot:\n%s\nwant:\n%s", formatted, string(raw))
	}
}

func TestDerefJSONResolvesAndRejectsMissing(t *testing.T) {
	doc := map[string]any{
		"components": map[string]any{
			"schemas": map[string]any{
				"EVSE": map[string]any{"type": "object"},
			},
		},
	}
	v, err := DerefJSON(doc, "#/components/schemas/EVSE")
	if err != nil || v == nil {
		t.Fatalf("expected EVSE lookup to succeed, got %v err=%v", v, err)
	}
	if _, err := DerefJSON(doc, "#/components/schemas/Missing"); err == nil {
		t.Fatalf("expected missing JSON pointer error")
	}
}
