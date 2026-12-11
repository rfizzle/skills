---
name: verification-layers
description: Use this skill when unit tests pass and the question is whether the software is right - choosing what evidence a parser, pipeline, protocol, storage or data-processing component needs beyond unit tests, or when the user mentions a replay corpus, recorded real data, differential tests against a reference implementation, property tests, a fuzzing corpus, mutation testing or "can these tests fail", fault injection, runtime invariants or "does the count reconcile", a soak test, upgrade and downgrade tests, a performance regression gate, a shadow comparison with the system being replaced, or a canary with abort criteria and a kill switch. Holds what each layer catches that the others cannot, the rule that keeps it honest, when to add it, and the rules across layers (a skip fails in CI, fallbacks off in tests). Not for timing and flaky tests (deterministic-tests), Go test mechanics (golang-testing), benchmark method (golang-performance), rollback mechanics (deploy), or the controls on agents (agent-guardrails).
license: MIT
metadata:
  author: rfizzle
  standard: agentskills.io
---

# Verification layers

A review of a gate built for agent-written code listed what it would not
catch: a parser that agrees with its own tests and not with real traffic,
tests that assert the wrong thing, loss that no test counts, behaviour
that shows only on the real target, a race between two real components,
and cost under load. All of those pass a green unit-test run with high
coverage. Each needs a different kind of evidence, and each kind has one
rule without which it proves nothing.

Unit tests show the code does what its author thought. The layers below
show the author was right.

## The layers

| Layer | Catches what the layers above cannot | The rule that keeps it honest | Add it |
|---|---|---|---|
| Replay of recorded real data | an implementation fitted to invented fixtures | recorded from a real system, each file with its origin and date; replayed deterministically with no live dependency; a slice held out from whoever writes the code | before the first component that consumes outside data |
| Differential test | the test and the code sharing one wrong reading | the reference is independent (another implementation, a standard tool run offline), and every difference is classified, not waved through | with each parser, encoder or resolver that has a reference |
| Property test | the cases nobody listed | the property is one a wrong implementation breaks: remove one condition from the code and the test must fail | where a rule relates two computations (a filter admits everything the rule admits; decode inverts encode) |
| Fuzzing | crashes and hangs on hostile input | the corpus is committed and replayed in the normal test run; fuzzing itself is time-boxed in CI; every crash becomes a corpus entry | with each parser of untrusted input |
| Mutation testing | tests that run code without asserting on it | run on the pure packages; the surviving share is gated at a number taken from a measured baseline, then only tightened | as soon as agents write tests for a pure package, not "later" |
| Fault injection | the unhappy paths: full buffer, slow consumer, dependency down, restart mid-work, churn | each named fault can be triggered in a test, and the test asserts what is counted and what recovers | with the first queue, buffer or external dependency |
| Runtime invariant | silent loss and drift in production | a conservation check the running system makes about itself (in = out + counted drops, agreeing with the source's own counter), exported and alerted on | with the first pipeline stage that can drop |
| Compatibility | an upgrade that strands data or config | upgrade, downgrade and old-configuration tests against the previous release's real artefacts; a breaking-change check on every schema | with the first persisted format or released config |
| Performance regression | slow decay | measured on a fixed machine, stored per run, compared statistically; gated only once its noise is known, and coarsely | tracked from the first baseline; gated later |
| Soak | leaks and slow growth | a stated duration and host count; growth under a stated rate; no restarts; the runtime invariant holding throughout | before each capability's production rollout |
| Shadow comparison | disagreement with the system being replaced, on live input | same inputs to both; every difference classified ours wrong, theirs wrong or out of scope; none of the first kind open | before the old system is retired |
| Canary and staged rollout | what only production shows | numeric abort criteria written before the rollout; a kill switch proved by a test; a rollback that has been exercised | every production rollout |

The numbers (the surviving share, the soak length, the abort thresholds)
are set from measurement and written where the project keeps its criteria
(`roadmap-criteria`). A threshold copied from elsewhere is a guess.

## Design so the layers can run

Most of these layers need the logic to run without the real environment.
Keep parsing, reassembly, rules and state machines in packages that take
bytes and values and need no privilege, network or device; keep the
adapters that touch the real thing thin, behind an interface the consumer
owns; let a check hold the import direction (`repo-tooling`,
`architecture-check`). Replay, fuzzing, property and mutation tests then
cover most of the code on any machine, and the slow tiers cover only the
adapters.

A walking skeleton exercises every layer once before any is built out: one
behaviour asserted by a unit test, a replay, a test on the real target and
a run in the deployed shape.

## Rules across the layers

- **A skip fails in CI.** A test that skips for a missing privilege, tool,
  platform feature or service is a failure when the CI variable is set.
  Locally it skips with the reason.
- **A skip that can never run is an error.** On the newest platform in the
  matrix, a version-gated skip fails: nothing will ever run that test.
- **Fallbacks are off in tests.** Where the code has variants and picks
  one at run time, each variant is tested with fallback disabled, so one
  cannot pass by silently using another.
- **Fixtures have provenance.** A fixture says where it was recorded, from
  what and when, and recorded data follows the handling rules agreed for
  it (what is scrubbed, who may read it).
- **Assert the behaviour, not that it started.** "It loads", "it
  compiles", "the pod is running" are not assertions about the feature.
- **Retries are visible.** A retried test is reported as retried, and a
  known flake carries a named marker (`deterministic-tests` has the
  quarantine rule; nothing is rerun until green).
- **Tests on a shared resource isolate by a unique marker** (a name, a
  path, an id made per test), so they can run in parallel and a stray
  event from a neighbour is not mistaken for the result.
- **Generated artefacts are diff-checked** (`repo-tooling`): regenerate in
  CI and fail on any difference.

## What still needs a person

Whether the tests assert the right thing, and whether the system is secure.
Mutation testing shows a test can fail; it does not show the expected value
is correct. Golden cases for the riskiest behaviour are written by a
person, and security is a review against a threat model
(`agent-guardrails`, `roadmap-criteria`).

## Gotchas

- A replay corpus recorded from the implementation under test is a
  snapshot of its bugs. Record at the source.
- A differential test whose reference shares code or a library with the
  implementation is not independent.
- Surviving mutants in code with no observable effect (logging, a
  redundant check) are noise; mark them equivalent with a reason instead of
  lowering the gate.
- Benchmarks as a merge gate on shared runners fail on noise and get
  ignored. Track first; gate on a fixed machine.
- A kill switch that was never pulled does not work. Its test is a
  production criterion.
- Counting loss in the component that loses it is not reconciliation. The
  count is compared with the source's own.

## Checklist

- [ ] Each component that consumes outside data replays recorded real
      data, with provenance, deterministically.
- [ ] Each parser of untrusted input has a committed fuzz corpus that the
      normal test run replays.
- [ ] Where a reference exists, a differential test runs against it.
- [ ] Pure packages have a mutation score with a gated number.
- [ ] Each named fault can be triggered in a test.
- [ ] Anything that can drop work counts it, and a runtime check
      reconciles the count with the source.
- [ ] Upgrade, downgrade and old-configuration tests exist for every
      persisted or released format.
- [ ] A skipped test fails in CI; variants are tested with fallback off.
- [ ] Production criteria name the soak, the shadow comparison and the
      rollout's abort numbers.
