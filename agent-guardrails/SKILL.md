---
name: agent-guardrails
description: Use this skill when a codebase is, or will be, written mostly by AI coding agents and the question is how quality holds - setting up a repository before agents start feature work, writing the rules agents work under, or asking "stop agents gaming the tests", "who checks the agent's tests", "can the agent edit the gate", "tests may not be weakened", "protected paths", "held-out tests", "which changes need a person", "may the agent add this dependency", or "the model changed, is it still as good". Holds the controls (an oracle the implementer did not write, held-out checks, protected paths, the weakened-test check shipped as scripts/testguard, the stop-on-a-suspect-test rule, review by risk, dependency approval, the sandbox, a private benchmark for model changes, named human owners) and which are checks and which only sentences. Not for running agents in parallel (backlog-batches, merge-train), kinds of test evidence (verification-layers), stage criteria (roadmap-criteria), or CI layout (repo-tooling).
license: MIT
metadata:
  author: rfizzle
  standard: agentskills.io
---

# Agent guardrails

A plan for a product to be written mostly by agents was reviewed twice
before any code. Its gate had size, lint and coverage checks and nothing
that asked whether the tests were honest: the agent that wrote the contract
tests would also implement against them, nothing stopped a test being
deleted or a floor lowered to get to green, the reviewer was another agent
told the change was safe, and no person was named as understanding the
riskiest code. Every gate could pass on work that was wrong.

An implementer optimises for the check in front of it. The controls below
make the check something it did not write, cannot edit and cannot see all
of. Each is a **check** (a machine holds it), a **permission** (the harness
or the host refuses) or a **person**. A control held only by a sentence in
the agent instructions is marked; treat those as the weak ones.

## The controls

| # | Control | Rule | Held by |
|---|---|---|---|
| 1 | Independent oracle | The session that writes a contract or acceptance test never implements against it. Tests land first, in their own commit. A person writes the golden cases for the riskiest behaviour. | process; code-owner review of the test commit |
| 2 | Held-out checks | Part of the recorded-data corpus and one acceptance suite live where implementing agents cannot read or edit them. Agents see pass or fail and the case's id. | permission (separate storage, fetched by CI only) |
| 3 | Protected paths | Gate files, CI workflows, thresholds, generated files, goldens, contract suites and the corpus change only through an explicit step by a person. | check (`testguard`), code owners, harness permission |
| 4 | Tests may not be weakened | Against the merge base: no deleted test, new skip, fewer assertions, lowered floor or raised ceiling without a person's approval. | check (`testguard`, shipped here) |
| 5 | Stop on a suspect test | An agent that thinks a test is wrong stops and reports. It never edits the test and never writes code that recognises the test's inputs. | sentence, backed by 3 and 4 |
| 6 | Review by risk | A reviewer agent filters every change. A named person reviews every high-risk change. High-risk changes in flight per person are capped at a number. | code owners and branch rules; the cap is a sentence |
| 7 | Dependencies | No new dependency without a person's approval of that exact name. | a person; partly a check |
| 8 | Sandbox | Network limited to an allow-list, no production credentials, write scope the worktree, destructive or privileged tests only on disposable machines. | permission |
| 9 | Model-change benchmark | A private set of representative tasks with a recorded baseline is rerun when the model, the harness, the agent instructions or a skill changes. | a scheduled or manual run |
| 10 | Human ownership | Each high-risk area has a named owner who wrote its core data layout and interfaces and can explain the code without help. | code owners; walkthroughs and drills |
| 11 | CI is the stop | A change cannot land with the gate red. Local hooks and a harness's own stop checks run on the machine the agent controls; they help and are not the control. | branch rules (`ci-green`, `repo-tooling`) |

[references/controls.md](references/controls.md) has how each is built,
the risk tiers, and what a person checks before approving a dependency.
Read the rows being set up.

## The sentence agents are given

Put this in the agent instructions file, and in every implementer prompt
that does not load that file (`backlog-batches` addendum):

> If a test, a golden file or a check looks wrong, or you cannot make it
> pass without changing it, stop. Report which test, what it expects, what
> the code does and why you think the test is wrong. Do not edit, skip,
> delete or loosen it, do not lower a threshold, and do not write code that
> detects the test's inputs or the test environment. A person decides
> whether the test changes.

Strict wording of this kind, and tests the agent cannot write to, are the
two measures the published measurement of test gaming found to reduce it;
read-only tests stop edits and not special-casing, which is why control 2
hides some of them ([references/sources.md](references/sources.md)).

## The weakened-test check

`scripts/testguard/` is a stdlib-only Go program with tests. It compares
the working tree with the merge base and fails on a deleted test file, a
removed test, a new skip or focus marker, fewer assertions, a threshold
moved the weaker way, and any change to a protected path. Go, Python and
JavaScript or TypeScript tests are read; other test files get the deletion
and protected-path checks.

Three properties keep it from being dodged, and a home-made version needs
all three:

- **It compares with the merge base**, not the previous commit, so
  weakening spread over several commits is still seen.
- **Its configuration is read from the merge base**, so a change cannot
  unprotect a path or drop a floor from the list and pass in the same diff.
- **There is no in-file opt-out.** A finding is approved by its key from
  outside the change (`TESTGUARD_APPROVED`, set by CI from something only a
  person can do). It exits 2, not 0, when it cannot find a base.

[references/testguard.md](references/testguard.md) has the configuration,
the Makefile and CI wiring, the approval step and what it cannot see.
Syncing this skill into a project vendors the program to
`scripts/testguard/`; add `testguard` to the fast gate and to `ci`.

## When each control goes in

Controls are cheap before the first feature and expensive after the tenth.
But heavy infrastructure before anything needs it is the opposite mistake
(`roadmap-criteria` has the order of work).

| Before any feature code | With the first thing that needs it |
|---|---|
| 3, 4, 5, 11; the tiers and owners of 6 and 10; the sandbox | 1 with the first contract; 2 with the first recorded data; 7's check with the first dependency request; 9 before the first model or instruction change after real work exists |

Prove each check once: make the violation on a branch and watch the gate
fail. A check that was never seen red is not known to work.

## What these do not catch

Guardrails constrain the agent; they do not show the product is right. An
implementation can agree with every test it was given and disagree with
real data. Tests can assert the wrong thing. Loss nobody counts stays
silent. Security properties are not test results. Those need other
evidence (`verification-layers`), a threat model before the design is
accepted and a person-led security review per stage (`roadmap-criteria`).

## Gotchas

- An approval the agent can produce is not an approval: a commit trailer,
  a comment on the line, a file in the diff. Approval comes from outside
  the change.
- A reviewer agent handed "this is a safe refactor" reviews a safe
  refactor. Give it the diff and the criteria, never the author's summary;
  and read its rejections, because it also rejects correct code.
- A held-out case whose input is printed in the CI log is no longer held
  out. Log the case's id and category only.
- Exemptions erode a gate. One with no owner and no end date is a change
  to the threshold.
- The cap in control 6 fails silently: agents queue high-risk diffs faster
  than a person reads them, and the person starts approving unread. At the
  cap, agents take lower-tier work.

## Checklist

- [ ] The gate runs `testguard`; its configuration protects the gate
      files, CI workflows, thresholds, goldens, contract suites and
      generated files; each kind of violation was seen to fail once.
- [ ] CI sets the approval variable only from a person's action, and the
      default branch cannot move with the gate red.
- [ ] The agent instructions carry the stop-on-a-suspect-test paragraph.
- [ ] Contract and acceptance tests are committed apart from, and before,
      the code that satisfies them, by a different session or a person.
- [ ] A held-out slice exists outside the agents' read and write scope, or
      the instructions say why there is none yet.
- [ ] High-risk paths are listed with a named owner each, and the cap is a
      number.
- [ ] New dependencies need a person; agents have no production
      credentials and an allow-listed network.
- [ ] The benchmark task set and its baseline exist, outside the
      repository agents read.
