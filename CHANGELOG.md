# Changelog

All notable changes to this repository. The format follows
[Keep a Changelog](https://keepachangelog.com/en/1.1.0/) and versions follow
[Semantic Versioning](https://semver.org/).

## [Unreleased]

## [0.16.0] - 2026-12-11

### Added

- `agent-guardrails`: the controls for a codebase written mostly by agents, each marked as a check, a permission, a person or only a sentence: an oracle the implementer did not write, held-out checks, protected paths, the rule that tests may not be weakened, the stop-on-a-suspect-test paragraph for agent instructions, review by risk with a cap per person, dependency approval, the sandbox, a private benchmark rerun on model or instruction changes, and named human owners. Ships `scripts/testguard/`, a stdlib-only Go check with tests that compares the working tree with the merge base and fails on a deleted test file, a removed test, a new skip or focus marker, fewer assertions, a lowered floor or raised ceiling, and any change to a protected path; its configuration is read from the merge base and approval comes only from outside the change. `scripts/sync` vendors it to a project's `scripts/testguard/` with the skill, hashed in the lock file.
- `roadmap-criteria`: a roadmap worked back from an end goal as features and closing criteria: the four tests a criterion passes (checkable, fails on an empty project, has its number, names its evidence) with rewritten examples, prototypes with a numeric pass line and a fallback stated before the run, the order of work (prototypes and a minimal gate before heavy infrastructure), a stable point with the threat model before design acceptance and a continue, narrow or stop decision, and production criteria met one capability at a time.
- `verification-layers`: the evidence beyond unit tests, as a table of what each layer catches, the rule that keeps it honest and when to add it: replay of recorded real data, differential, property, fuzzing, mutation, fault injection, runtime invariants, compatibility, performance regression, soak, shadow comparison and staged rollout; with the rules across layers (a skip fails in CI, fallbacks off in tests, fixtures with provenance, visible retries).

### Changed

- `codebase-assessment`: a skills lens with a fixed report (`references/skills-conformance.md`): the repository's current state, then for every shared skill, listed from the source at run time, whether it applies and where the repository conforms, has a gap or deviates, with evidence; the skills that do not apply and why; and what is lacking, in order. Assess-only.
- `backlog-batches`: the prompt addendum gains TESTS AND PROTECTED PATHS, which carries the stop-on-a-suspect-test paragraph of `agent-guardrails`.
- `repo-tooling`: the recommended gates gain the weakened-test check; the weekly bump workflow stages `scripts/testguard` when present.
- `golang-testing`: the fuzz corpus is committed and replayed by the plain test run, with `-fuzz` time-boxed in CI; points at `verification-layers`.
- `plan-feature`: the description sends a multi-stage roadmap to `roadmap-criteria`.
- `project-docs`: `docs/roadmap.md` joins the document set for the end goal and each stage's closing criteria; tasks, dates and work-item ids stay in the tracker.

## [0.15.0] - 2026-12-09

### Added

- `explainer-animation`: an incident, architecture or plan explained as a film for slide decks (MP4, GIF, a clip and a still per step, flat or isometric) and as a self-contained replay page, both built from one story file with provenance on every record. Ships the build, validation, layout, render, replay and export scripts with their tests, a vendored GSAP, seven hand-adapt pattern pages, and references for the story format, the design rules, the checks and the history. Nothing invented is shown without the "Illustrative" mark, counts are computed, and the checks run in a headless browser the skill does not install.

### Removed

- `guided-ops`, `cloudflare-edge` and `credential-rotation`: they were about running the owner's own hosts and devices, not building or running a repository's code, so they do not belong in the shared set. `project-docs` no longer names the device page or the exposure list (`docs/edge.md`) that they owned.

### Changed

- `project-docs`: a README for a public tool that a stranger must choose may add one section that explains the idea (the problem, a short terminal session, a comparison with the nearest alternatives), under about half the file and cut if the README passes about 150 lines or hides the install line; the README is "a short front page; links out", not "one screen". The README skeleton gains the optional sections for a public tool; an internal library or service keeps the short form.
- Postmortems (`service-operations`, and the template in `project-docs`) separate the root cause from contributing factors, stop a chain of whys only at a preventable change, list missed signals, and say how each action item will be verified.
- `plan-feature`: every plan carries a pre-mortem (`references/pre-mortem.md`, adapted from the `challenge` skill in `alirezarezvani/claude-skills`, MIT). Assumptions are rated by confidence and impact, the low-confidence high-impact ones go in the plan with the check that retires them landed first, and the weakest link, the one-way doors and a continue or re-plan rule are named. A plan with nothing risky says so in one line.
- Rules adapted from `alirezarezvani/claude-skills` (MIT; `red-green-proof`, `commit-craft`, `slo-architect`): `deterministic-tests` and `iterate` require a regression test to go red again with the fix reverted, and `iterate` asks for the cause labelled Proven, Inferred or Unknown; `git-workflow` runs the fast gate on every commit of a series with `git rebase -x` and rotates a pushed secret first; `service-operations` asks for an error-budget policy before the first burn-rate alert.
- Removed duplicated content so each topic has one home. `golang-testing` points at `deterministic-tests` for timing, flaky tests and `testing/synctest` (the Go-version and quarantine facts moved into its Go reference) and drops its table-test and basic `httptest` tutorial. The pprof, performance-debug and Prometheus-alert references in `golang-troubleshooting` and `golang-performance` are gone: reading profiles stays with the measurement references, exposing pprof and continuous profiling in `golang-observability`, and the optimization cycle in `golang-performance` is a pointer to the measurement workflow. `golang-troubleshooting` keeps only the Go-specific debugging rules, and its Cross-References sections (and that of `golang-performance`) are now short "Not for" lists. `golang-observability` drops `rum.md`; the rule stays in its `SKILL.md`.
- `golang-benchmark` is merged into `golang-performance`: one skill now covers measuring (benchmarks, pprof, traces, benchstat, CI regression gates) and the bottleneck-to-fix patterns, and its references moved over unchanged. Projects that vendored `golang-benchmark` should sync `golang-performance` instead.

## [0.14.0] - 2026-11-17

### Added

- `deterministic-tests`: why a test passes here and fails in CI or under load, and the rules that stop it: wait on state and never on time, time only under a fake clock or when time is the behaviour, no elapsed-time assertions, the specific expected value, an assertion broken on purpose once. Ships the wall-clock check for Go tests (`scripts/test-time-check.bash`), the lint rules for play and browser tests, the stress run, and the procedure for a failure seen only in CI, with a Go and a browser reference.
- `codebase-assessment`: an assessment answers one question against a finish line and changes nothing: the plan and agent count are shown before anything runs, evidence is gathered a tier below with no hypothesis handed over, the session judges and confirms each finding, peers are named and measured, the report leads with the answer and lists what was checked and sound, and filing is limited so the backlog does not grow without bound. A reference lists the evidence for each lens (conformance, tests, gates, structure, parity, process, library), and a periodic form covers the check every N items of an unattended run.

### Changed

- `backlog-batches`: a landed item's worktree and branch are removed at the landing when they are this run's, merged and clean, instead of being left for the user; the run sheet gains a disk floor, a time budget per size and a ledger of launches; a stall sweep at every landing and status stops silent agents and stray background tasks; reports carry the run's clock and an estimate from measured rates; a wait on the owner holds one item, not every slot. The prompt gains a COMMANDS paragraph: one plain command per call from the worktree's root, files changed with the edit tool, only the agent's own processes stopped and by PID, hooks never bypassed.
- `merge-train`: the worktrees and branches a green train landed are removed before the next wave; builders carry the COMMANDS paragraph; a sweep at each train; the cache trimmer's PID is recorded so the run stops it.
- `checkpoint`: a resume prompt of at most four lines for the next session; a hand-off note for another repository's session, with a template (`references/handoff.md`); Running rows say when each started and are checked when written; a merged, clean worktree the session created no longer needs its own yes.
- `ci-green`: a section on spending CI runs: one push per landing, a failure seen only in CI reproduced in the job's image at the runner's size before a fix is pushed, one job rerun once with a reason, no second verification of a commit that is already green, and every watched run reported with its duration.
- `repo-tooling`: a `ci-local` target that runs a CI job in its image at runner size on a clean export, repeated on request.
- `ui-component-contract`: a render check before the owner review (`references/render-check.md`): a script for sideways overflow, nested scroll, clipped text, overlapping siblings, uneven control heights and elements that look interactive and are not, then a look at a screenshot of each changed story. `ui-exploration` runs it on each direction.
- `golang-testing`: the review checklist points at `deterministic-tests` for sleeps, polls and elapsed bounds.

## [0.13.0] - 2026-11-17

### Changed

- `repo-tooling`: a new reference, `makefile-structure.md`, for the layout of a Makefile in a repository of any language: a fixed preamble with `pipefail`, areas split into `mk/` fragments, recipes of at most three commands with the rest in scripts, `.PHONY` beside each target, parameters that never take an environment variable's name, descriptions of at most 80 characters, one help recipe that prints names with digits and sizes its column, gate names written once in group variables that bundles and CI slices are built from, and an audit list. The skeleton in `makefile.md` follows it, and the skill now triggers on any repository's Makefile.
- `go-auth`: verifying a token's signature is not validating its claims, with the expired, not-yet-valid and wrong-audience tests that prove it; rows no tenant owns are widened into reads only and written through a separate tenant-only method; three invariants for editable roles when the owner asks for them; the session id is never returned in the sign-in response body; required tests gain the least-privileged user through the real middleware, every route outside an explicit public list refusing an anonymous caller, and a tenant administrator's write to a shared row.
- `ui-patterns`: a callback for an action that can fail returns a promise, so a unit below the screen shows progress and the outcome without calling the API; every nav item and in-app link resolves to a route, and an unbuilt destination or action is left out.
- `golang-security`: a secret is never a command-line flag and a command that prints configuration redacts it; a key generator writes 0600 and refuses to overwrite.
- `golang-design-patterns`: the shutdown example restores default signal handling after the first signal, so a second one ends a hung drain.

## [0.12.0] - 2026-11-16

### Changed

- `api-topology`: the map no longer scrolls sideways on a large API: the map panel grows past the text column to fit its widest lane (up to 1760px), a lane with more cards than that wraps onto further rows, connectors run their horizontal leg in the gap between lanes, a connector label that would land on another shows only while its connector is selected, and the up and down arrow keys step through the rows of a wrapped lane.

## [0.11.0] - 2026-11-14

### Added

- `merge-train`: many builders in parallel without a full gate each: builders run narrow checks on their own packages (race, strict limits, generators), one integrator stacks finished branches on a train branch and runs one full gate per one to three items; a register assigns migration numbers and shared lists before launch; every builder in a wave branches from the same train tip; semantic conflicts keep both intents with a test; a holistic review of each train before it lands; a stop point for a hard deadline.

### Changed

- `backlog-batches`: names `merge-train` for runs where a gate per item is too expensive.

## [0.10.0] - 2026-11-13

### Changed

- `ui-component-contract`: story data sits off the convenient boundary; step 2 lists every way to trigger each outcome and every starting state, and a composition gets a flow for each pair of flows that change the same state, with a `Triggers` column in the composition card; step 6.3 limits unit tests to logic a story cannot reach cheaply and asserts what a story renders or announces in its play, word for word.
- `svelte-frontend`: the unit-test rule is a pointer to `ui-component-contract` step 6.3, so it has one home.
- `repo-tooling`: the GitHub runner for a private repository is 2 vCPU; workers, shards and stress settings are sized for it, and the plan's included minutes are read before adding shards.

## [0.9.0] - 2026-11-10

### Added

- `design-system`: how an app uses a shared design: the one place that names the design-system repository and its package scope; one design per app, recorded in `AGENTS.md`; the install; Components, Compositions, Widgets and Layouts imported, Templates and Dashboards copied from the installed release into a screen and adapted; schemes and code fonts through `restoreTheme`, `setTheme` and `setCodeFont`; a missing unit, prop, variant or state goes upstream (inventory first) and never into a local fork; upgrades; what an app may add; React follows the same split once a design ships a `-react` package.

### Changed

- `svelte-frontend`, `design-tokens`, `ui-component-contract`, `storybook-layout`, `ui-exploration` and `ui-sketch` each distinguish the design-system repo from an app on a design. Apps import units from the design's package and never wrap, copy or restyle them; a widget a project builds itself uses Zag.js instead of bits-ui; `cn` and `Icon` come from the design; the import check allows `@zag-js/*` in `lib/components` and the design's packages everywhere.
- `design-tokens`: colour schemes are `[data-theme]` overrides of the roles rather than a `.dark` block; a Tailwind default (`font-sans`, `font-mono`, `ease-out`, the type scale) is never redefined, only added to (`font-body`, `font-code`, `ease-snappy`, `text-2xs`), and the class lint fails on one; an app adds domain roles under new names, registered in every scheme its design ships.
- `ui-component-contract`: "reuse first" checks the design's inventory; a generic unit is built in the design-system repo, and apps write cards only for features, app frames and screens.
- `storybook-layout`: the design-system repo's roots (adding `Widgets`, `Templates`, `Dashboards`) beside an app's; library units are never re-storied in an app; one story file per unit with play tests after the visual stories, replacing the `<Unit>/Flows` child, which made some units folders and others leaves.
- `ui-exploration` and `ui-sketch` work on the app's design; a new design or a change to a design's look is explored in the design-system repo.
- `ui-patterns`, `plan-feature` and its UI inventory send a generic unit an app on a design lacks upstream (an `Upstream` classification, a design-system story released first); `svelte-frontend`'s Storybook preview switches `[data-theme]` schemes and its story tests run the default scheme and one of the opposite brightness.

## [0.8.0] - 2026-11-08

### Added

- `api-topology`: the one picture every API and schema gate shows the owner: a JSON model of only the roots, endpoints, schemas and tables the story touches, each change marked and referenced unchanged nodes as names alone, rendered by dependency-free scripts into an interactive page (lanes ordered under what points at them, dotted connectors, an inspector with fields, generated JSON and usage, change highlighting with "was", an "only changes" filter, light and dark) and into the ASCII tree pasted in the conversation; `check.mjs` refuses dangling references and unmarked changes; the map lives under `.agents/topology/`, excluded locally, and is never committed.

- `flow-map`: the same treatment for a business flow: participants as swimlanes, ordered steps with decision branches, asynchronous and external steps, a failure path with a recovery on every step that can fail, entity state transitions with an owner, and the guarantees only the whole path makes, each naming its steps; rendered as an interactive page and as the numbered text sequence; steps carry the endpoint and screen ids so the three references line up; the flow document under `docs/flows/` is written from the accepted map.
- `ui-sketch`: the exploration round outside the codebase for a unit that does not exist yet: static HTML fragments on the project's tokens with real copy, one page with direction tabs, desktop and phone widths, the five async states and both themes, the round table and the recommendation, narrowing to one kept direction that becomes the brief for `ui-component-contract`; the check refuses lettered names, lorem ipsum, two kept directions and a round of one, and warns on literal colours, scripts and network loads.
- `groom`: the story lifecycle (`drafted`, `groomed`, `running`, `done`, `parked`), the reference each layer needs before a story is groomed, the order (flow, then shape, then look), the `Reference` section that puts the text form and the acceptance line into the story so an implementer in a worktree builds from it, and the rule that only groomed stories launch.

### Changed

- `plan-feature` files stories `drafted` and hands them to `groom`; its story template carries a `Status` line; `backlog-batches` launches only groomed items; `ui-exploration` keeps the Storybook round for redesigns and sends new units to `ui-sketch`; `ui-component-contract` takes the kept sketch as its brief; `contract-spec` presents a flow's gate as its flow map; `iterate` gates cross-module changes on it.
- `plan-feature` puts the map beside a plan with a schema or API story and names it as what the owner sees for those layers; `iterate` gates schema and API contract rows on it; `connect-rpc` and `api-contract` draw their step-5 gate from the real diff on it; `golang-database` makes the storage lane the schema gate; `contract-spec` links the API gate's map.

## [0.7.0] - 2026-11-08

### Added

- `checkpoint`: the one report shape for "what's the status", "now what" and "what do you need from me" (needs you first, then landed, running, blocked, next three), the state note the next context needs before a summary or the end of a session, and the rule that "did you do X" is answered with evidence gathered now.
- `guided-ops`: directing the owner through a console, dashboard or device the agent cannot drive: blocks of at most three numbered steps with what the owner should see, physical actions in a message of their own, the agent does everything it can reach itself and asks for missing access once with the reason, secrets never cross the chat, every item in a UI decision gets an answer, and a device record in the runbooks.
- `cloudflare-edge`: the one way a service is exposed: a tunnel with an Access policy per hostname, never a port forward, vendor relay or public SSH port; the new-hostname procedure, the dashboard map by product area, the host side of a tunnel, and a quarterly audit.
- `credential-rotation`: after an incident or exposure: contain, back up and prove the restore, rebuild, then rotate one credential at a time with an old-refused and new-accepted probe; never a vault master key, disk key or recovery set without a fresh verified export; revoke what is not needed again; the record added to the incident postmortem.

### Changed

- `repo-tooling`: a `skills-sync` target (`SKILLS_REF=<tag>`) and a weekly skills-bump workflow that re-vendors the newest release and opens the pull request, since Renovate cannot regenerate the lock file's hashes.
- `backlog-batches` reports in the `checkpoint` shape and copies its run sheet beside the state note before a session may end; `project-docs` names the device record's home under runbooks.
- `backlog-batches` gains the backlog artifact source: a document the harness hosts, read and marked by the orchestrator, so the backlog travels without a commit; a pasted list becomes one. A markdown file is only ever one the project names, with no example path the agent could adopt. The run sheet example is an artifact-backed run with no attribution trailer. `.plan/` is no longer named anywhere: `checkpoint` keeps the state note at `.agents/state.md`, excluded through `.git/info/exclude` rather than a project's `.gitignore`.

## [0.6.0] - 2026-11-08

### Added

- `ui-exploration`: the round that puts the choice before the polish for a new or redesigned UI unit: one question, three or four directions that disagree on a named axis, each a complete on-token unit shown at true size under an `Explorations` Storybook root, a hand-over with a recommendation, then narrowing on the owner's "closest, and what is still off" until one direction is kept and promoted through `ui-component-contract`; the exploration directory is gitignored and deleted at promotion.

### Changed

- `ui-component-contract` gains the exploration step between the draft card and the a11y spec pass; `iterate` and `plan-feature` send a look with more than one plausible answer to it; `storybook-layout` adds the `Explorations` root and `svelte-frontend` the `explorations` row of the import table.

## [0.5.0] - 2026-11-08

### Added

- `git-workflow`: the commit discipline in one place: stage named paths (never `-A`, `.` or `-a`) and read the cached diff, Conventional Commits with a body that says why and no tracker ids, one change per commit, amend and rebase only what has not left the machine, fast-forward landing, worktrees beside the repository, and the push as the owner's decision through `ci-green`'s gate. `plan-feature` and the AGENTS.md template point to it.
- `ci-green`: the push discipline after a day of red runs nobody saw: the push gate is the CI target, not the fast gate; a push is watched and a red run is fixed forward before anything else lands; a flaky check is a bug; a check that encodes a product fact names it; and a pre-push hook that refuses a push onto a red or still-running default branch unless the push carries a `Fixes-CI:` trailer or a revert, then runs the CI-only fast checks on the pushed head.

### Changed

- `repo-tooling` names the pre-push hook beside pre-commit; `plan-feature` and the AGENTS.md template state the push rule once, as `git-workflow`'s.
- `backlog-batches`: the run sheet names a landing gate (the CI target) beside the per-item gate, and the orchestrator runs it once on a batch's final head before reporting the head ready to push (`ci-green`).

## [0.4.0] - 2026-11-07

### Added

- `svelte-frontend`: the framework skill the UI skills defer to: Svelte 5 runes, bits-ui as the primitive library, the `web/src` layout with an import-direction check, Svelte CSF stories, the vitest, Storybook and Playwright test stack, lint and format, and the embedded SvelteKit build.
- `frontend-api-client`: one typed path from the contract to a screen, for Connect-ES (default) and OpenAPI clients: generated code, one transport, error normalisation with field errors, data layer rules, and fake transports in tests.
- `browser-e2e`: the Playwright tier: what earns an end-to-end test, the run against the built image, role locators and page markers, seeding through the API, per-worker auth state, CI caching and the flaky-test quarantine.
- `connect-rpc`: the default API contract: buf layout and generation, proto style, versioning by package with `buf breaking` against the last tag, the error code mapping with field violations, server wiring and tests. OpenAPI-first with ogen stays the alternative in `api-contract`.
- `go-http-server`: the shape of `internal/platform/http`: stdlib mux, `http.Server` timeouts, the fixed middleware order, serving the embedded SPA without shadowing the API, streaming, the outbound client and per-client rate limiting.
- `go-auth`: the default authentication and authorization shape: opaque server sessions in a `__Host-` cookie, CSRF through SameSite and the required header, argon2id and TOTP, hashed API keys, the principal in context, one authorization function per operation, the tenant filter in every query, and the browser side.
- `go-background-jobs`: durable jobs on the project database with no broker: the jobs table, claim and lease, bounded workers, retry and dead state, schedules, the outbox for email and webhooks, outbound integrations, metrics and tests.
- `go-library`: the library case: exported API minimalism, no globals, `Example` tests, module versioning and compatibility checks.
- `container-image`: the image policy: one static binary on `ghcr.io/rfizzle/static`, no distro base or package install in any stage, digest pinning with the weekly base rebuild, base signature verification, keyless signing with provenance and SBOM, scanning with dated exceptions, and the hardened runtime shape.
- `deploy`: from a release tag to a running service: the image under systemd through Podman Quadlet with Cloudflare Tunnel in front, environments, the migrate-then-restart sequence, rollback by digest, secrets, host baseline and the deploy runbook.

### Changed

- Connect RPC is the default contract; `api-contract`, `go-project-layout`, `release`, `iterate`, `plan-feature`, `contract-spec` and `repo-tooling` name it beside OpenAPI. `api-contract` names ogen once and defines the Problem Details field-error shape.
- `ui-patterns`, `ui-component-contract`, `storybook-layout` and `plan-feature` share one five-layer model (components, compositions, features, layouts, screens), the contract's state story names, and the `<Unit>/Flows` file for play tests.
- `repo-tooling` points at `container-image` for the image, and gains a local loop (`make dev`, `make seed`), a supply-chain section (SHA-pinned actions, least-privilege tokens, gitleaks, `go mod verify`), proto targets, Renovate auto-merge and hold rules, and the frontend CI rows. The library's own CI pins actions by SHA and reads Node from `.nvmrc`.
- `service-operations` adds the after-incident procedure and postmortem page, states the two alert severities as one rule with `golang-observability`, and names the rollback command; `release` and the runbook template no longer carry deploy placeholders; `project-docs` lists `docs/incidents/`.
- `golang-security` defers to `go-auth` for sessions and credentials, keys the rate limiter per client, points secrets loading at `repo-tooling`'s typed config, and checks the dialled address for SSRF.
- `golang-testing` examples use the standard library only and the review checklist has a flaky-test policy; `golang-design-patterns` states the time, money and duration rules; `golang-database` matches the jobs table's claim query and requires `migrate up` to succeed on a schema already ahead of the binary.
- `design-tokens` adds the utility-discipline rules (class sorting, no `@apply` in units, `@utility` for three or more uses).

## [0.3.0] - 2026-11-07

### Added

- `storybook-layout`: the one Storybook sidebar shape: fixed roots in a fixed order, one entry per unit by its code name with `Default` first, extra files only as `Flows`, `Examples` or a named part, and every screen under `Screens`.

## [0.2.1] - 2026-11-05

### Fixed

- docscheck follows `include`, `-include` and `sinclude` lines, so `make` targets defined in a vendored `mk/gates.mk` count as the project's own.
- CI names the Node test files, which Node 22 needs.

## [0.2.0] - 2026-11-05

### Added

- `skillscheck -sum <file>` verifies a lock file other than `shared.sum`, and hashing accepts a single file, so a project can vendor go-scaffold's gate kit and check it the same way. Existing sums are unchanged.

### Changed

- PostgreSQL, OpenAPI-first HTTP, a container image and the `internal/modules` layout are defaults a project's `AGENTS.md` may override, not rules. `golang-database` allows SQLite through `database/sql`; `repo-tooling` and `release` cover GoReleaser/systemd packaging and `buf breaking`; `go-project-layout` and `contract-spec` accept a flat `internal/`.

## [0.1.1] - 2026-11-05

### Changed

- `backlog-batches` run-sheet example, `project-docs` sources and docscheck test strings no longer name local paths or other repositories.

## [0.1.0] - 2026-11-05

First tagged release.

### Added

- `plan-feature`: one plain-English plan the owner accepts (outcome, decisions with recommendations, per-layer stories in landing order: schema, API contract, backend, components, view, end-to-end) before anything is filed.
- `contract-spec`: draft a module or cross-module flow contract, get it accepted as a summary, then move the contract into code and cut the module spec to its purpose.
- `iterate`: the small path for changing existing code; no new spec, a gate only when a contract moves.
- `api-contract`: spec-first OpenAPI, additive changes in `/api/v1`, breaking changes in a new version with `Sunset`, `oasdiff` in CI, RFC 9457 errors.
- `golang-database`: pgx/v5 repositories, transactions and queue claims, reversible migrations with expand/contract.
- `go-project-layout`: `cmd/`, `internal/app` composition root, `domain` and `platform` leaves, modules, consumer-side interfaces.
- `repo-tooling`: Makefile targets, pinned toolchain, multi-stage Dockerfile on rfizzle/images, Compose, CI and Renovate.
- `release`, `service-operations`: SemVer releases and changelogs; health, logs, metrics, flags, runbooks and restore drills.
- `ui-patterns`, `ui-component-contract`, `design-tokens`, `a11y-review`: framework-neutral UI development and UX patterns.
- `scripts/sync -r <tag>` vendors a release tag instead of the working tree.
- `scripts/validate-skills.mjs`, a Makefile with `make check`, and CI.

### Changed

- `project-docs` is reorganised around contracts living in code; it absorbs the former `repo-align` as `references/align.md` and uses date-slug decision ids.
- `golang-spf13-cobra`, `golang-spf13-viper` and `golang-design-patterns` are cut to the rules a model would not follow unprompted.
- `golang-testing` names tests for the behaviour they prove.
- `create-skill` says when a skill is worth writing and how to keep it small.

### Removed

- `repo-align` (now part of `project-docs`).
