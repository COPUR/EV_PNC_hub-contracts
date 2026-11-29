# EV_PNC_hub-contracts — Active TODO Checklist

- [x] Consolidate `origin/claude/project-thread-r4vout` (67 files), `CLAUDE.md`, `.github/CODEOWNERS`, `review.yml`, and pinned `auditor.yml` onto `main` while preserving `.gitleaks.toml`.
- [x] Add `tests/test_hub_contracts.py` verifying `SHA256SUMS`, `pins.json`, YAML/JSON specs & profiles, Hubject `StatusCode` mapping, and Gherkin `.feature` files.
- [x] SHA-pin all GitHub Actions in `.github/workflows/contracts-drift.yml` with top-level `permissions: contents: read`.
- [x] Run unit tests and clean Python cache directories (`__pycache__`, `.pytest_cache`).
- [ ] Review weekly `contracts-drift.yml` upstream diffs before bumping `_sources/pins.json`.
