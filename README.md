# EV_PNC_hub-contracts

Hub specs, conversion tables, Gherkin conformance features, and SHA-pinned vendor contracts for Hubject (OICP/OPCP), GIREVE (OCPI/PNCP), and e-clearing.net (ECHX) on the **EV_PNC** platform (`ROA` Squad).

## 1. Point of View and value pitch

- **Point of view:** `EV_PNC_hub-contracts` is the platform's data-driven roaming specification boundary (`components_v2_1.csv`: `I=0.00`, `A=1.00`) — keeping volatile third-party hub specs, profile deviations, and conformance features decoupled from runtime adapter code.
- **Business value:** Prevents costly commercial/technical surprises during Hubject and GIREVE onboarding (`K1-H`, `K2`, `K6`, `K9`) by encoding every protocol deviation, status-code mapping, and confidence label (`fact`, `inference`, `unknown`) as auditable data rather than buried Java conditionals.
- **Product value:** Drives both `EV_PNC_hub-gateway` production adapters (via CI-checked vendored `profiles/`) and `EV_PNC_simulator` mock hubs (`K9`) from one pinned, drift-monitored source of truth.

## 2. Exposed services and contracts

The table below reflects the repository manifest state. CI fails if it drifts once manifest automation (`PLT-71` / `PLT-75`) is enabled after the `PLT-76` two-repo pilot.

| Service | Interface (REST / event / MCP) | Version | Exposure (public / partner / internal) | Spec (Swagger / OpenAPI / AsyncAPI / MCP) | ASP catalog |
|---|---|---|---|---|---|
| none — pinned vendor contracts, hub profiles & conformance specs only (`hub-contracts`) | OICP 2.3 / OPCP / OCPI 2.2.1 profiles & PNCP/OPCP AsyncAPI | `pinned` ([_sources/pins.json](_sources/pins.json)) | internal / vendor-derived | [_sources/](_sources/pins.json), [profiles/README.md](profiles/README.md), [profiles/hubject-opcp-events.asyncapi.yaml](profiles/hubject-opcp-events.asyncapi.yaml), [profiles/gireve-pncp-events.asyncapi.yaml](profiles/gireve-pncp-events.asyncapi.yaml) | gated on `PLT-76` pilot |

## 3. ASP registration (Api-Souq-Plus)

- **Manifest:** none yet — manifest filename (`api-manifest.yaml` / `.api-manifest.yaml`) and schema are governed by `PLT-70` and the `PLT-76` two-repo pilot.
- **Last registered:** not yet registered — ASP catalog integration and automated README badge updates are gated on the `PLT-76` pilot (`EV_PnC_Consent_contracts` + one runtime service); bulk pushes across 81 repositories are prohibited.
- **How it stays current:** Once `PLT-76` lands, a GitHub App scoped exclusively to `COPUR/Api-Souq-Plus` (no cross-repo write PATs) will register non-redistributed contract metadata idempotently on push to `main` and release tags, without bulk-pushing to 81 repositories.

## 4. Architecture Vision (BDAT)

- **Vision last reviewed:** `2026-12-04 Europe/Istanbul` — Drafted under `ROA-46` (`application-architect`); pending layer-owner reviews — Business: `business-architect`; Data: `data-architect`; Application: `application-architect`; Technology: `technology-architect`; Pipeline: `cicd-devsecops`. Next review due `2027-06-02` (180-day target-4 cadence).
- **ADRs and diagrams:** [specs/README.md](specs/README.md) (hub ADRs `0001`–`0006` and `122` `RH-*` requirements), [ADR-0001 Translate at the edge](https://github.com/COPUR/EV_PNC_docs/blob/main/docs/adr/0001-translate-at-the-edge.md), [ADR-0005 Hub sequencing](https://github.com/COPUR/EV_PNC_docs/blob/main/docs/adr/0005-hub-sequencing.md), and [ADR-0021 Zero-Python](https://github.com/COPUR/EV_PNC_docs/blob/main/docs/adr/0021-zero-python-enterprise-stack-guardrail.md).

```mermaid
flowchart LR
    Upstream["Upstream Vendor Specs\n(Hubject OICP 2.3 / OPCP)"] -->|"SHA-pinned (_sources/pins.json)\n+ weekly drift check"| Sources["_sources/\n(SHA256SUMS verified)"]
    Sources --> Profiles["profiles/\nDeviations, 2.3->2.2.1 table,\nStatusCode map, AsyncAPI"]
    Profiles -->|"make sync-check"| Gateway["EV_PNC_hub-gateway\n(Adapters)"]
    Profiles -->|"K9 mock generation"| Sim["EV_PNC_simulator\n(Hub Mocks)"]
    Specs["specs/ (122 RH-* reqs,\ntraceability.csv, Gherkin)"] --> GoCheck["Go 1.27 cmd/hub-contracts\n(--check + go test -race)"]
    Profiles --> GoCheck
```

### 4.1 Business (owner: business-architect)

- **Current state:** Holds `122` structured requirements (`RH-<HUB>-<AREA>-<NNN>`) across Hubject, GIREVE, and e-clearing.net, Gherkin conformance suites (`@mock`, `@sandbox`, `@pending-confirmation`), hub ADRs `0001`–`0006`, and [specs/traceability.csv](specs/traceability.csv). All requirements carry explicit confidence tags (`fact`, `inference`, `unknown`).
- **Target vision:** Reach depth `4` (`business-depth-map.md`) by closing `@pending-confirmation` items with written Hubject/GIREVE answers (`TR-13`, `TR-14`, `K2`, `K6`, `K7`) and validating `@sandbox` scenarios during post-gate hub certification.
- **Gaps:** No third-party hub replies or sandbox access exist yet (`2026-12-04 truth report`: `K1-H`, `K2`, `K6`, `K7` `UNKNOWN`); `@sandbox` tests cannot run without hub credentials; customer-facing onboarding journeys live outside this spec bundle.

### 4.2 Data (owner: data-architect)

- **Current state:** Stores SHA-pinned OpenAPI/AsyncAPI vendor artifacts (`_sources/pins.json` + `_sources/SHA256SUMS`), YAML conversion tables (`profiles/ocpi-2.3.0-to-2.2.1.conversion.yaml`), Hubject status-code mappings (`profiles/hubject-authorize-statuscode.mapping.yaml`), PNCP/OPCP AsyncAPI descriptors (`profiles/gireve-pncp-events.asyncapi.yaml`, `profiles/hubject-opcp-events.asyncapi.yaml`), and `specs/traceability.csv`.
- **Target vision:** Maintain zero untracked vendor drift via weekly upstream checks, keep licence boundaries intact (`CC BY-SA 4.0` Hubject attribution, `CC BY-ND 4.0` OCPI structural mappings only), and align PNCP/OPCP AsyncAPI schemas with `EV_PNC_ocpi-model`.
- **Gaps:** GIREVE `PNCP 1.2.0` live behaviour and Hubject `10 s` authorize timeout edge cases remain `@pending-confirmation` (`02-tech-stack.md` §9); AsyncAPI `3.0.0` normalization for `Api-Souq-Plus` awaits `PLT-76`.

### 4.3 Application (owner: application-architect)

- **Current state:** Pure specification & Go `1.27` validation component (`components_v2_1.csv`: `hub-contracts`, `Ca=5 Ce=0 I=0.00 A=1.00 D'=0.00`), consumed by `hub-core`, `hub-hubject`, `hub-gireve`, `hub-echx`, and `simulator` (`ADP`/`SDP`/`SAP` clean). `EV_PNC_hub-gateway` CI fails if its vendored `profiles/` diverge from this repo's pinned commit.
- **Target vision:** Publish tagged semantic releases of `profiles/` consumed uniformly by `EV_PNC_hub-gateway` and `EV_PNC_simulator` (`H-01`, `K9`), feeding `Api-Souq-Plus` contract cataloging once `PLT-76` lands.
- **Gaps:** `EV_PNC_simulator` mock hub `@happy`/`@error` scenarios (`K9`, `PLT-42`/`PLT-43`) are not yet green in CI; no `api-manifest.yaml` yet (`PLT-70`/`PLT-76`).

### 4.4 Technology (owner: technology-architect; cicd-devsecops for the pipeline)

- **Current state:** Go `1.27` (`go.mod`, `gopkg.in/yaml.v3 v3.0.1`) pin checker & drift CLI (`cmd/hub-contracts`, migrated from Python under `ADR-0021`). CI runs `go vet ./... && go test -race -v ./...`, `go run ./cmd/hub-contracts --check`, weekly upstream drift workflow (`.github/workflows/contracts-drift.yml`), `EV_PNC_infra-modules@f00e29f8` (`forbid-python: true`, `gitleaks`), and `review / verdict` pinned to `36e19a31` (`req-id-pattern: ""`).
- **Target vision:** Enforce immutable SHA/tag pins across all downstream consumers (`hub-gateway`, `simulator`), integrate `oasdiff` / `@asyncapi/diff` checks (`PLT-71`/`PLT-75`), and validate public redistribution compliance (`repo-plan-v2.md` §6).
- **Gaps:** Automated `oasdiff`/AsyncAPI diff gate (`PLT-75`) is not yet wired; public vs private redistribution check for `_sources/` (`repo-plan-v2.md` §6) remains an open governance confirmation.

## 5. Domain position, rules, KPIs and compliance

- **Domain position:** `Roaming / Hub Contracts & Profiles` (`EV_PNC_hub-contracts`, Supporting specification library, target depth `4`). Downstream consumers (`Ca=5`): `EV_PNC_hub-gateway` (`hub-core`, `hub-hubject`, `hub-gireve`, `hub-echx`) and `EV_PNC_simulator`. Zero upstream runtime dependencies (`Ce=0`).
- **Key business rules:**
  - Every requirement in `specs/` cites a verifiable source or project decision; uncertainties stay tagged `inference` or `unknown`.
  - `_sources/` files are strictly generated/fetched from [_sources/pins.json](_sources/pins.json) and never hand-edited.
  - `profiles/` changes propagate to `EV_PNC_hub-gateway` and must pass `make sync-check` there.
  - Gherkin tags separate `@mock` (CI), `@sandbox` (post-gate hub credentials), and `@pending-confirmation` (unverified hub rules).
- **KPIs:** Direct technical prerequisite for **`K9`** (mock hubs `@happy` & `@error` green in CI) and evidence baseline for **`K1-H`**, **`K2`**, **`K6`**, **`K7`** ([go-no-go.md](https://github.com/COPUR/EV_PNC_docs/blob/main/docs/pilot/go-no-go.md)).
- **Regulatory notes:** Licensing compliance tracked explicitly: Apache-2.0 for first-party files, CC BY-SA 4.0 for Hubject-derived `_sources/` ([_sources/ATTRIBUTION.md](_sources/ATTRIBUTION.md)), and CC BY-ND 4.0 boundary for OCPI (names/types/mappings only, no verbatim spec prose). KVKK Art. 9 (`TR-05`) and hub commercial gates (`K4`–`K7`) remain open.
- **Requirements:** [specs/README.md](specs/README.md), [specs/traceability.csv](specs/traceability.csv) (`122` `RH-*` requirements), and [EV_PNC_docs `go-no-go.md`](https://github.com/COPUR/EV_PNC_docs/blob/main/docs/pilot/go-no-go.md).
- **Business-depth rating:** `4` (Target `4`) — last reviewed `2026-12-04 Europe/Istanbul` by `application-architect` (`ROA-46`, pending `business-architect` and remaining BDAT layer-owner reviews). Next pass due `2027-06-02`.

## Layout & Checks

| Path | Content |
|---|---|
| [_sources/](_sources/pins.json) | Pinned public vendor files (OICP 2.3 EMP/CPO OpenAPI, OPCP MO subsets) verified against [_sources/SHA256SUMS](_sources/SHA256SUMS) |
| [profiles/](profiles/README.md) | Hub deviation profiles, OCPI 2.3.0->2.2.1 conversion table, authorize status mapping, PNCP/OPCP AsyncAPI |
| [specs/](specs/README.md) | `122` `RH-*` requirements, hub ADRs `0001`–`0006`, Gherkin features, and [specs/traceability.csv](specs/traceability.csv) |
| `cmd/`, `internal/` | Go `1.27` pin checker, drift CLI, and unit tests |

```bash
go vet ./... && go test -race -v ./...   # profiles parse, traceability & SHA256SUMS verified
go run ./cmd/hub-contracts --check       # _sources/ matches SHA256SUMS and valid pins
```

## License

Apache-2.0 for our own files. Hubject-derived files keep CC BY-SA 4.0; OCPI is CC BY-ND 4.0 so only names, types and mapping rules are recorded, never spec text.
