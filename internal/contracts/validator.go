// Package contracts validates Hubject, GIREVE, and e-clearing hub profiles, pinned OpenAPI/JSON
// vendor contracts, SHA256SUMS integrity, specs/traceability.csv, and upstream commit pins.
package contracts

import (
	"bufio"
	"bytes"
	"crypto/sha256"
	"encoding/csv"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"gopkg.in/yaml.v3"
)

var (
	reSHA1   = regexp.MustCompile(`^[0-9a-f]{40}$`)
	reSHA256 = regexp.MustCompile(`^[0-9a-f]{64}$`)
	reReqID  = regexp.MustCompile(`^RH-[A-Z0-9-]+-\d{3}$`)
)

// PinsFile matches _sources/pins.json.
type PinsFile struct {
	Note string            `json:"note"`
	Pins map[string]string `json:"pins"`
}

// ValidateSourcesChecksums verifies _sources/pins.json and _sources/SHA256SUMS against files on disk.
func ValidateSourcesChecksums(root string) []string {
	var errs []string
	sourcesDir := filepath.Join(root, "_sources")
	pinsPath := filepath.Join(sourcesDir, "pins.json")
	pinsBytes, err := os.ReadFile(pinsPath)
	if err != nil {
		return []string{fmt.Sprintf("read %s: %v", pinsPath, err)}
	}
	var pins PinsFile
	if err := json.Unmarshal(pinsBytes, &pins); err != nil {
		return []string{fmt.Sprintf("parse %s: %v", pinsPath, err)}
	}
	for _, k := range []string{"oicp-emp-2.3-api-doc", "oicp-cpo-2.3-api-doc", "opcp"} {
		sha := pins.Pins[k]
		if !reSHA1.MatchString(sha) {
			errs = append(errs, fmt.Sprintf("pins.json: invalid commit SHA for %q: %q", k, sha))
		}
	}

	sumsBytes, err := os.ReadFile(filepath.Join(sourcesDir, "SHA256SUMS"))
	if err != nil {
		errs = append(errs, fmt.Sprintf("read SHA256SUMS: %v", err))
		return errs
	}
	expected := map[string]string{}
	sc := bufio.NewScanner(bytes.NewReader(sumsBytes))
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" {
			continue
		}
		fields := strings.Fields(line)
		if len(fields) != 2 || !reSHA256.MatchString(fields[0]) {
			errs = append(errs, fmt.Sprintf("SHA256SUMS malformed line: %q", line))
			continue
		}
		expected[fields[1]] = fields[0]
	}
	if len(expected) == 0 {
		errs = append(errs, "SHA256SUMS contains no entries")
	}

	for fname, want := range expected {
		p := filepath.Join(sourcesDir, fname)
		b, rerr := os.ReadFile(p)
		if rerr != nil {
			errs = append(errs, fmt.Sprintf("missing pinned source %s: %v", fname, rerr))
			continue
		}
		sum := sha256.Sum256(b)
		got := hex.EncodeToString(sum[:])
		if got != want {
			errs = append(errs, fmt.Sprintf("checksum mismatch for %s: want %s got %s", fname, want, got))
		}
		if strings.HasSuffix(fname, ".json") {
			var v any
			if jerr := json.Unmarshal(b, &v); jerr != nil {
				errs = append(errs, fmt.Sprintf("%s invalid JSON: %v", fname, jerr))
			}
		} else if strings.HasSuffix(fname, ".yaml") || strings.HasSuffix(fname, ".yml") {
			var v any
			if yerr := yaml.Unmarshal(b, &v); yerr != nil {
				errs = append(errs, fmt.Sprintf("%s invalid YAML: %v", fname, yerr))
			}
		}
	}
	return errs
}

// ValidateProfiles ensures all YAML/AsyncAPI profiles parse cleanly and have non-empty mappings.
func ValidateProfiles(root string) []string {
	var errs []string
	profilesDir := filepath.Join(root, "profiles")
	entries, err := os.ReadDir(profilesDir)
	if err != nil {
		return []string{fmt.Sprintf("read profiles/: %v", err)}
	}
	yamlCount := 0
	for _, ent := range entries {
		if ent.IsDir() {
			continue
		}
		name := ent.Name()
		if !strings.HasSuffix(name, ".yaml") && !strings.HasSuffix(name, ".yml") {
			continue
		}
		yamlCount++
		p := filepath.Join(profilesDir, name)
		b, rerr := os.ReadFile(p)
		if rerr != nil {
			errs = append(errs, fmt.Sprintf("read %s: %v", name, rerr))
			continue
		}
		var doc any
		if yerr := yaml.Unmarshal(b, &doc); yerr != nil {
			errs = append(errs, fmt.Sprintf("profiles/%s YAML parse error: %v", name, yerr))
			continue
		}
		m, ok := doc.(map[string]any)
		if !ok || len(m) == 0 {
			errs = append(errs, fmt.Sprintf("profiles/%s must decode to non-empty YAML mapping", name))
			continue
		}
		if cpath, ok := m["contract"].(string); ok && cpath != "" {
			if _, serr := os.Stat(filepath.Join(profilesDir, filepath.FromSlash(cpath))); serr != nil {
				errs = append(errs, fmt.Sprintf("profiles/%s: referenced contract %q missing", name, cpath))
			}
		}
	}
	if yamlCount < 6 {
		errs = append(errs, fmt.Sprintf("expected >= 6 profile YAML files, found %d", yamlCount))
	}
	return errs
}

// ValidateSpecs verifies specs/traceability.csv references valid contracts, features, and requirement IDs.
func ValidateSpecs(root string) []string {
	var errs []string
	specsDir := filepath.Join(root, "specs")
	tracePath := filepath.Join(specsDir, "traceability.csv")
	f, err := os.Open(tracePath)
	if err != nil {
		return []string{fmt.Sprintf("open %s: %v", tracePath, err)}
	}
	defer f.Close()

	cr := csv.NewReader(f)
	records, err := cr.ReadAll()
	if err != nil {
		return []string{fmt.Sprintf("parse traceability.csv: %v", err)}
	}
	if len(records) < 2 {
		return []string{"specs/traceability.csv has no data rows"}
	}

	featureFiles := map[string]bool{}
	_ = filepath.WalkDir(specsDir, func(path string, d os.DirEntry, werr error) error {
		if werr == nil && !d.IsDir() && strings.HasSuffix(d.Name(), ".feature") {
			featureFiles[d.Name()] = true
		}
		return nil
	})

	idx := map[string]int{}
	for i, c := range records[0] {
		idx[strings.TrimSpace(c)] = i
	}
	seenIDs := map[string]bool{}
	for i, rec := range records[1:] {
		reqID := strings.TrimSpace(rec[idx["requirement_id"]])
		if !reReqID.MatchString(reqID) {
			errs = append(errs, fmt.Sprintf("traceability line %d: invalid requirement_id %q", i+2, reqID))
		}
		if seenIDs[reqID] {
			errs = append(errs, fmt.Sprintf("traceability line %d: duplicate requirement_id %q", i+2, reqID))
		}
		seenIDs[reqID] = true

		contract := strings.TrimSpace(rec[idx["contract"]])
		if contract != "" && contract != "-" && !strings.HasPrefix(contract, "proposed ") {
			for _, part := range strings.Split(contract, ";") {
				part = strings.TrimSpace(part)
				if part == "" || strings.HasPrefix(part, "http") || strings.HasPrefix(part, "proposed ") {
					continue
				}
				if sp := strings.IndexByte(part, ' '); sp >= 0 {
					part = part[:sp]
				}
				if hash := strings.IndexByte(part, '#'); hash >= 0 {
					part = part[:hash]
				}
				if _, serr := os.Stat(filepath.Join(root, filepath.FromSlash(part))); serr != nil {
					errs = append(errs, fmt.Sprintf("%s: missing contract %q", reqID, part))
				}
			}
		}
		acc := strings.TrimSpace(rec[idx["acceptance"]])
		if acc != "" && acc != "-" {
			for _, feat := range strings.Split(acc, ";") {
				feat = strings.TrimSpace(feat)
				if feat == "" || !strings.HasSuffix(feat, ".feature") {
					continue
				}
				if !featureFiles[feat] {
					errs = append(errs, fmt.Sprintf("%s: missing acceptance feature %q", reqID, feat))
				}
			}
		}
	}
	if len(seenIDs) < 100 {
		errs = append(errs, fmt.Sprintf("expected >= 100 requirements in traceability.csv, got %d", len(seenIDs)))
	}
	return errs
}

// ComputeChecksumsMap returns sorted filename->sha256 pairs for files in _sources.
func ComputeChecksumsMap(dir string) (map[string]string, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	out := map[string]string{}
	for _, ent := range entries {
		if ent.IsDir() {
			continue
		}
		name := ent.Name()
		if !strings.HasSuffix(name, ".yaml") && !strings.HasSuffix(name, ".json") {
			continue
		}
		if name == "pins.json" {
			continue
		}
		b, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil {
			return nil, err
		}
		sum := sha256.Sum256(b)
		out[name] = hex.EncodeToString(sum[:])
	}
	return out, nil
}

// FormatSHA256SUMS formats deterministic sorted checksum lines matching sha256sum output.
func FormatSHA256SUMS(sums map[string]string) string {
	keys := make([]string, 0, len(sums))
	for k := range sums {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	var b strings.Builder
	for _, k := range keys {
		b.WriteString(sums[k])
		b.WriteString("  ")
		b.WriteString(k)
		b.WriteByte('\n')
	}
	return b.String()
}
