package contracts

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
)

var upstreamRepos = map[string]string{
	"oicp-emp-2.3-api-doc": "hubject/oicp-emp-2.3-api-doc",
	"oicp-cpo-2.3-api-doc": "hubject/oicp-cpo-2.3-api-doc",
	"opcp":                 "hubject/opcp",
}

// CheckUpstream queries GitHub API HEAD SHAs for pinned upstream Hubject repositories.
// Returns matching/divergent commit map and nil error when upstream matches all pins.
func CheckUpstream(ctx context.Context, root string) (bool, map[string][2]string, error) {
	pinsPath := filepath.Join(root, "_sources", "pins.json")
	b, err := os.ReadFile(pinsPath)
	if err != nil {
		return false, nil, err
	}
	var pins PinsFile
	if err := json.Unmarshal(b, &pins); err != nil {
		return false, nil, err
	}

	client := &http.Client{Timeout: 15 * time.Second}
	diffs := map[string][2]string{}
	for key, slug := range upstreamRepos {
		req, err := http.NewRequestWithContext(ctx, http.MethodGet,
			"https://api.github.com/repos/"+slug+"/commits/HEAD", nil)
		if err != nil {
			return false, nil, err
		}
		req.Header.Set("Accept", "application/vnd.github+json")
		req.Header.Set("User-Agent", "copur-evpnc-hub-contracts/1.0")
		if tok := strings.TrimSpace(os.Getenv("GITHUB_TOKEN")); tok != "" {
			req.Header.Set("Authorization", "Bearer "+tok)
		}
		resp, err := client.Do(req)
		if err != nil {
			return false, nil, fmt.Errorf("fetch %s HEAD: %w", slug, err)
		}
		body, _ := io.ReadAll(resp.Body)
		resp.Body.Close()
		if resp.StatusCode != http.StatusOK {
			return false, nil, fmt.Errorf("github API %s returned HTTP %d", slug, resp.StatusCode)
		}
		var commit struct {
			SHA string `json:"sha"`
		}
		if err := json.Unmarshal(body, &commit); err != nil {
			return false, nil, err
		}
		if commit.SHA != "" && commit.SHA != pins.Pins[key] {
			diffs[key] = [2]string{pins.Pins[key], commit.SHA}
		}
	}
	return len(diffs) == 0, diffs, nil
}

// DerefJSON resolves local relative JSON Pointer fragments or sub-object $refs in-memory.
func DerefJSON(doc any, ref string) (any, error) {
	if !strings.HasPrefix(ref, "#/") {
		return nil, fmt.Errorf("only local JSON pointers supported in DerefJSON, got %q", ref)
	}
	parts := strings.Split(ref[2:], "/")
	cur := doc
	for _, p := range parts {
		p = strings.ReplaceAll(strings.ReplaceAll(p, "~1", "/"), "~0", "~")
		m, ok := cur.(map[string]any)
		if !ok {
			return nil, fmt.Errorf("pointer %q traversed non-object segment %q", ref, p)
		}
		next, exists := m[p]
		if !exists {
			return nil, fmt.Errorf("pointer %q missing key %q", ref, p)
		}
		cur = next
	}
	return cur, nil
}
