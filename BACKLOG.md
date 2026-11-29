# EV_PNC_hub-contracts — TOGAF ADM & SDLC Backlog

## Completed (Wave 1)
- [x] **ROA-HC-01 (Vendor Contract Pins & Profiles)**: Pinned OICP 2.3 EMP/CPO and OPCP OpenAPI specs (`_sources/pins.json`, `SHA256SUMS`), Hubject/GIREVE/e-clearing profiles, OCPI 2.3.0→2.2.1 conversion table, and Hubject `StatusCode` mapping.
- [x] **ROA-HC-02 (Requirements & Gherkin Conformance)**: Authored 122 hub requirements (`specs/*/spec.md`), ADRs `0001`–`0006`, `specs/traceability.csv`, and 21 Gherkin `.feature` suites.
- [x] **ROA-HC-03 (Verification & Hygiene Gates)**: Added `tests/test_hub_contracts.py`, SHA-pinned `contracts-drift.yml`, pinned `auditor.yml` (`required-checks: "review / verdict"`), `review.yml`, `CLAUDE.md`, `.github/CODEOWNERS`, and `.gitignore` artifact guardrails.

## Next Waves (Wave 2–3)
- [ ] **ROA-HC-04 (`Q-ERR-1`)**: Confirm Hubject `StatusCode` refusal mapping against live Hubject QA / support and promote `confidence: inference` → `fact`.
- [ ] **ROA-HC-05 (Phase 5 e-clearing.net)**: Promote e-clearing.net OCPI 2.2.1 profile inferences after Charge Club connection test access.
