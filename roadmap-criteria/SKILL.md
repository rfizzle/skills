---
name: roadmap-criteria
description: Use this skill when a product, a rewrite or a large multi-capability build needs a roadmap, stages or milestones with closing criteria, and when the user asks "what is the end goal", "how do we know it is done", "write the roadmap", "what are the stages", "exit criteria", "is this ready for production", "what should we prototype first", "what order do we build in", "continue or stop", or wants a roadmap's criteria reviewed. Holds the method - work back from the end goal; features and criteria, not tasks or dates; criteria that can be checked and that an empty project fails; prototypes with a numeric pass line and a fallback stated before the run; a stable point with a continue, narrow or stop decision; the threat model before designs are accepted; production criteria met one capability at a time. Not for planning one feature into stories (plan-feature), making a story ready (groom), the controls on agents (agent-guardrails), which test evidence to build (verification-layers), or cutting a release (release).
license: MIT
metadata:
  author: rfizzle
  standard: agentskills.io
---

# Roadmap criteria

A roadmap for a product in three capabilities was reviewed before work
began. Its stages closed on criteria such as "an empty project passes
every gate" (it always does), "differences explained" and "no unexplained
loss" (who decides?), its prototypes had no number that would count as
failure and no plan for missing it, heavy test infrastructure came before
anything needed it, and the security review was one line at the end. Every
stage could be declared closed without the product being nearer to done.

A roadmap here is the end goal, the stages that lead to it, and the
criteria that close each stage. It lists features and criteria. It has no
tasks and no dates; those are stories (`plan-feature`).

## 1. The end goal first

Write, before any stage:

- **Capabilities**: one row each, "the system is done when ...", in terms
  a user or operator could observe.
- **Properties across all of them**: each with its own criterion. The
  usual ones: honest about loss or error (everything dropped or skipped is
  counted), bounded cost (a budget, measured on real hardware), portable
  (the platforms listed), safe (a threat model, least privilege, a kill
  switch), understood by people (a named owner who can explain it),
  operable (staged rollout, a runbook per alert), maintainable (one gate).
- **Not goals**: what it will not do.

Then work backwards. A stage exists because a later one needs it; a stage
nothing later depends on is cut.

## 2. A criterion that can close a stage

Each row is a feature and its criterion. A criterion passes all four:

1. **Checkable.** It names a command and its result, a measurement, an
   artefact that exists, or a named person's recorded decision. Two people
   given the evidence agree whether it holds.
2. **An empty project fails it.** Ask what does nothing, a stub or a
   deleted test suite would score. If they pass, the criterion measures
   absence.
3. **It has its number**, or says which stage sets the number and that it
   is written into the roadmap when known. "Fast", "low", "most" are not
   numbers.
4. **It names its evidence**: the test, result file or record that will be
   linked when it closes.

| Fails the test | Why | Rewritten |
|---|---|---|
| An empty project passes every gate | so does no gate at all | The gate fails on a deliberate violation of each check |
| Differences from the old system are explained | any sentence explains | Every difference is classified ours wrong, theirs wrong or out of scope; none of the first kind is open |
| No unexplained loss | unfalsifiable | Counted loss agrees with the source's own counter within the stated margin |
| Performance is acceptable | no number | Cost stays under the stated budget at the stated load on the named machine; result file kept |
| Security reviewed | by whom, against what | A person-led review against the threat model passed; each finding closed or accepted by a named person |
| Tests pass | which tests, of what | The behaviour is asserted at each layer the design names, including a replay of recorded data |

## 3. Order of work

1. **Decisions.** The open choices, each recorded: owners by name, which
   capability ships first, where real hardware and CI come from, the
   platforms supported.
2. **Prototypes and a minimal gate, together.** The prototypes settle the
   design risks; the gate (format, lint, tests, generated-file check, in
   CI) exists so nothing lands unchecked. Nothing heavier yet.
3. **Recorded real data** to test against, when the product processes
   data from outside (`verification-layers`).
4. **Infrastructure, each piece because something named needs it**: the
   full gate and agent controls (`agent-guardrails`), environments, the
   harness. A piece with no consumer in the next stage waits.
5. **A walking skeleton**: one thin path through every layer, on the real
   target, asserted at every test layer, observing only.
6. **Definition: the stable point** (section 5).
7. **The shared foundation** every capability sits on.
8. **Capabilities.** They may be built in parallel. Each goes to
   production alone, in the order decided, by the production criteria.

## 4. Prototypes

- A prototype answers one named risk: the thing that, if false, changes
  the design. It is throwaway, lives outside the gate, and is deleted when
  its stage closes.
- Before it runs, write its **pass line as a number** (the share, the
  size, the rate, on which machine, at which version) and its
  **fallback**: the narrower thing built if the line is missed.
- Its result is a kept file with the measurement and how it was taken
  (`project-docs`: a dated research file).
- A miss triggers the fallback; it does not move the line. Moving the
  line afterwards is a new decision, recorded, by the owner.

## 5. The stable point

One stage ends the exploring. It closes when:

- the **threat model** is written by its named owner, covering every
  component and the boundaries between them, with abuse cases
  (`security-architecture` has a template), **before** any design is
  accepted;
- each design has a decision record that lists its unverified items, and
  each item is closed by a linked measurement or accepted as a risk by a
  named person;
- budgets and limits are written into the roadmap as numbers;
- each prototype result is compared with its pass line and the decision
  is recorded: **continue, narrow** (the fallback) **or stop**;
- the end goal at the top is amended to match.

After it, the criteria change only by a recorded decision.

## 6. Production criteria, per capability

Each capability meets these on its own before the next one starts its
rollout. The numbers are set at the stable point.

| Criterion | Holds when |
|---|---|
| Security review | a person-led review of this capability's risky surface against the threat model passed |
| Shadow comparison | where it replaces something, outputs compared on the same inputs; every difference classified; none of "ours wrong" open |
| Soak | for the stated time on the stated number of hosts: cost under budget, growth under the stated rate, counted loss reconciles, no restarts |
| Compatibility | every supported platform passes; upgrade, downgrade and old-configuration tests pass |
| Staged rollout | canary, then by group, with numeric abort criteria, a kill switch shown by a test, and a rollback that has been exercised (`deploy`) |
| Incident drill | the on-call person diagnoses the injected faults from the runbooks alone |
| Walkthrough | the area's owner explains the code to the team without help |
| Operations | a runbook per alert and an owner (`service-operations`) |
| Old system retired | only after every row above holds |

The techniques behind the soak, shadow, compatibility and rollout rows are
in `verification-layers`.

## Where it lives

The roadmap is `docs/roadmap.md`, listed in `docs/README.md`: the end
goal, the stages and their closing criteria, and nothing else. Tasks,
dates, owners' to-do lists and work-item ids stay in the tracker
(`project-docs`). It is shown to the owner for acceptance and edited
when a stage closes or a criterion changes. Beside it in the
repository sit the things it cites or produces: decision records, dated
prototype results, the threat model. A stage's features become epics through `plan-feature`,
whose pre-mortem is this method at the size of one feature.

## Gotchas

- A criterion met by writing a document ("design documented") closes on
  the document's existence. Close on what the document lets someone do or
  decide.
- "The stated number" that is never stated. The stage that sets each
  number has a row saying so, and the stable point fails while any is
  blank.
- Security review only in the last stage finds design faults when they
  cost the most. The threat model gates design acceptance and a review
  gates each capability.
- Two capabilities going to production together share one soak and one
  rollback; a fault cannot be assigned to either.
- A long, unmeasured stage of infrastructure. If nothing in the next stage
  consumes it, it is speculation.

## Checklist

- [ ] The end goal lists capabilities, cross-cutting properties and
      non-goals, each with a criterion.
- [ ] Every criterion is checkable, fails on an empty project, has its
      number or the stage that sets it, and names its evidence.
- [ ] Every prototype has a numeric pass line and a fallback written
      before it ran, and a kept result.
- [ ] Prototypes and a minimal gate precede heavy infrastructure; each
      piece of infrastructure names its consumer.
- [ ] A stable point exists with a threat model before design acceptance
      and a recorded continue, narrow or stop decision.
- [ ] Capabilities reach production one at a time against written
      production criteria, with a security review each.
- [ ] No tasks, dates or work-item ids; the roadmap is `docs/roadmap.md`.
