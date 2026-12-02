// Command hub-contracts validates pinned vendor contracts, hub profiles, traceability, and upstream pins.
package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"

	"github.com/COPUR/EV_PNC_hub-contracts/internal/contracts"
)

func main() {
	check := flag.Bool("check", false, "verify pinned _sources checksums, profiles, and specs")
	checkUpstream := flag.Bool("check-upstream", false, "check if upstream Hubject commits moved ahead of pins")
	updatePins := flag.Bool("update-pins", false, "update _sources/pins.json from upstream HEAD commits")
	root := flag.String("root", ".", "repository root path")
	flag.Parse()

	absRoot, err := filepath.Abs(*root)
	if err != nil {
		fmt.Fprintf(os.Stderr, "resolve root: %v\n", err)
		os.Exit(1)
	}

	if *checkUpstream || *updatePins {
		ok, diffs, uerr := contracts.CheckUpstream(context.Background(), absRoot)
		if uerr != nil {
			fmt.Fprintf(os.Stderr, "upstream check failed: %v\n", uerr)
			os.Exit(1)
		}
		if *updatePins && !ok {
			pinsPath := filepath.Join(absRoot, "_sources", "pins.json")
			raw, _ := os.ReadFile(pinsPath)
			var pf contracts.PinsFile
			_ = json.Unmarshal(raw, &pf)
			for k, pair := range diffs {
				pf.Pins[k] = pair[1]
			}
			out, _ := json.MarshalIndent(pf, "", "  ")
			_ = os.WriteFile(pinsPath, append(out, '\n'), 0o644)
			fmt.Printf("updated %d upstream pin(s) in %s\n", len(diffs), pinsPath)
			return
		}
		if !ok {
			for k, pair := range diffs {
				fmt.Printf("DRIFT %s: pinned=%s upstream=%s\n", k, pair[0], pair[1])
			}
			os.Exit(1)
		}
		fmt.Println("upstream pins are up to date")
		return
	}

	// Default / --check
	_ = check
	var errs []string
	errs = append(errs, contracts.ValidateSourcesChecksums(absRoot)...)
	errs = append(errs, contracts.ValidateProfiles(absRoot)...)
	errs = append(errs, contracts.ValidateSpecs(absRoot)...)
	if len(errs) > 0 {
		for _, e := range errs {
			fmt.Fprintf(os.Stderr, "ERROR: %s\n", e)
		}
		os.Exit(1)
	}
	fmt.Println("hub-contracts: OK (_sources SHA256SUMS, profiles, and specs verified)")
}
