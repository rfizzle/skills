# The controls in detail

How each control in the table is built. Read the sections being set up.

## 1. Independent oracle

The order of work for anything with a contract:

1. A person writes the decision and the interface (`contract-spec` for a
   module or flow).
2. One session writes the contract or acceptance tests from that text. It
   does not see an implementation. The tests are committed on their own and
   reviewed by the area's owner. From then on they are a protected path.
3. A different session implements against them, in its own worktree, with
   the tests read-only.
4. A third reads the diff when the risk tier asks for it.

A test and the code it tests written in one session share one reading of
the requirement, including the wrong one. For the riskiest behaviour (the
cases where a wrong answer is expensive and hard to notice) a person writes
the golden inputs and expected outputs by hand and records how each was
worked out. Where an independent implementation or reference tool exists,
it is a third oracle (`verification-layers`, differential tests).

## 2. Held-out checks

- A share of the recorded-data corpus and one acceptance suite are stored
  outside the repository the agents work in: another repository or bucket
  that only the CI job's identity can read.
- The gate job fetches them, runs them and reports pass or fail with each
  failing case's id and category. It does not print inputs or expected
  values, and it does not upload them as artefacts the agent can fetch.
- The visible share is what agents develop against. The held-out share
  answers one question: did the work generalise, or fit the cases it saw.
- A held-out failure goes to a person, who decides what the agent is told.
  Each case shown to an agent moves to the visible share and is replaced.

## 3. Protected paths

List them once, in `testguard.conf`, and mirror the list in the code-owner
file and in the harness's own deny rules:

- the gate: Makefile fragments for gates, CI workflows, hook scripts, lint
  and size configuration, threshold files, `testguard.conf` itself;
- oracles: golden files, snapshot directories, contract and conformance
  suites, the visible corpus;
- generated files (they change only by running the generator, and the
  drift check in `repo-tooling` proves it);
- the agent instructions file and the vendored skills.

Three layers, because each has a hole: the harness's permission stops the
edit at the time it is tried and only on a machine configured for it; the
check catches it in any clone; code-owner review is the person. An agent
that is refused stops and reports the exact edit it wanted
(`backlog-batches` has the refusal rule).

## 6. Review by risk

Size decides whether an agent reviews a change (`backlog-batches`). Risk
decides whether a person must. They are separate questions.

| Tier | A change that touches | Review |
|---|---|---|
| high | a trust boundary or privileged code; authentication, authorisation, cryptography or secrets; a core data layout, schema, wire format or exported interface; the concurrency or state machine other code relies on; a protected path; a new dependency; anything that deletes or rewrites stored data | the named owner reads the diff; a security-sensitive one also gets the security review the project uses |
| medium | behaviour inside one module, behind an unchanged interface | an independent reviewer agent, given the diff and the criteria |
| low | documentation, added tests, internals with no behaviour change | the gate |

- The tiers are paths in the code-owner file, not a judgement made per
  change. A path nobody listed is medium.
- The reviewer agent is a filter. Its approval never replaces the person in
  the high tier, and its findings are evidence to read, with a failure
  scenario each, not orders.
- The cap is a number per person per week, written in the agent
  instructions. It is the rate at which that person can read with care.
  Work is scheduled to it; the number is not raised to fit the work.

## 7. Dependencies

Before approving a new dependency a person checks, at the registry and not
from the agent's description:

- the exact name exists, and is the project intended (a name an agent
  recalled may not exist, or may be a look-alike someone registered);
- it is maintained, licensed compatibly, and not replaceable by the
  standard library or something already imported;
- the version is pinned and the lockfile change contains only it and what
  it brings.

The blunt check is `protect` on the manifest and lockfile; it also stops
the update bot's version bumps, so approve those by rule in CI. A finer
check that fails only on a dependency name absent at the merge base is
not shipped here; it is a few lines over the manifest diff per ecosystem.

## 8. Sandbox

- **Network**: an allow-list: the package proxy or registries, the source
  host. Nothing else resolves.
- **Credentials**: none for production, none long-lived. A token an agent
  holds is scoped to the repository and expires with the session.
- **Write scope**: its worktree. Other checkouts, the home directory and
  the harness's own settings are read-only or invisible.
- **Destructive, privileged or host-changing tests** run only on machines
  made for the run and thrown away after: never the workstation, never a
  shared host.
- The agent instructions say what a refusal means: stop and report.

## 9. Model-change benchmark

- Ten to thirty tasks taken from this repository's history, across its
  kinds of work: each is a starting commit, the prompt as it was given, and
  a check that decides pass (the tests that landed with the real change,
  held back from the starting tree).
- Kept outside the repository agents read, so instructions cannot be tuned
  to it by accident and a model cannot have seen the answers in context.
- A baseline is recorded per task: pass or fail, gate failures on the way,
  `testguard` findings, turns or cost.
- Rerun on a change of model, harness version, agent instructions or a
  shared skill. Compare task by task. A drop on a task is read before the
  change is adopted; a public leaderboard says nothing about this codebase.

## 10. Human ownership

Code nobody on the team can explain is a debt that comes due in an
incident. Per high-risk area:

- one named owner, in the code-owner file;
- the owner writes the core data layouts and interfaces by hand; agents
  implement against them;
- a scheduled walkthrough: the owner explains each part to the team
  without an agent's help; what could not be explained is the finding;
- an incident drill before production: the on-call person diagnoses two
  or three injected faults from the runbooks alone.

The walkthrough and drill are production criteria (`roadmap-criteria`).

## Sessions and shared files

One feature per session, with what is done and what is next written where
the next session reads it (`checkpoint`). Files every parallel change
touches are assigned before launch (`backlog-batches`, shared conflict
files; `merge-train`, the register).
