# The skills lens: a repository against every shared skill

The question: what state is this repository in, what does it lack, and
where has it deviated from the shared skills. The finish line is fixed (the
skills at a named commit), so nothing is asked of the owner except which
repository and whether to go. It reads and runs read-only commands. It
changes nothing in the repository and writes its report outside it.

`project-docs/references/align.md` goes deeper on documents and has a
reconcile phase; this lens covers every skill at the depth of its rules
and stops at the report. When the documents row needs detail, run that
file's Assess steps and cite the result.

## 0. Inputs and the plan

- The repository, and the commit assessed (`git rev-parse --short HEAD`;
  say if the tree is dirty).
- The skills source: the path in the project's Makefile (`SKILLS_SOURCE`),
  else `../skills`, else the personal skills directory. Record its commit.
  The standard is the source as it stands, not the copies the repository
  vendored.
- The plan shown before anything runs (section 2 of the skill): how many
  skills were found, how many look applicable, how many agents and how
  they are grouped, and which bundled checkers will be run.

## 1. Current state

Facts, each with the command or path that produced it. No verdicts yet.

| Fact | From |
|---|---|
| languages and size: files and lines per language, top-level layout | the tree, excluding vendored and generated code |
| the command interface: targets, which is the fast gate, which CI runs | the Makefile or equivalent, the CI workflow files |
| every gate step, and what runs only in CI | the gate target, the workflows |
| tests: count by kind, and whether the gate passes at this commit | the test files; one run of the gate, if it costs nothing |
| thresholds: coverage floor, size and complexity limits, with values | their files |
| hooks, code owners, branch rules visible in the tree | hook directory, code-owner file |
| documents: root files and lines, the `docs/` tree, agent instructions | the tree |
| skills vendored: names, the lock's tag or commit, how far behind the source | `.agents/skills/`, `shared.sum`, `git log <tag>..HEAD` in the source |
| activity: last commit date, commits in the last 90 days, release tags | `git log`, `git tag` |
| what the project says it is for, and what is planned and unbuilt | README, agent instructions, the tracker file if the project names one |

## 2. List the skills, from the source, now

```bash
ls <source>/*/SKILL.md
```

Read each one's `name` and `description` from its frontmatter. Never work
from a list in this file, a README table or memory: the set changes, and a
skill missed here is a skill never assessed. State the count in the report.

## 3. Applicability

One verdict per skill, each with a reason and the evidence for it:

- **applies**: the repository has the thing the skill is about (the
  language, a UI, a database, an image, a release, more than one
  implementation of an interface), or the skill is about how any
  repository is worked on.
- **applies, nothing built yet**: the project's stated purpose needs it
  and nothing exists. Everything in it is a gap; report it as one row.
- **does not apply**: the thing is absent and nothing states a need. Give
  the fact (no file of that language, no HTTP server, no frontend
  directory), with the command that showed it.
- **not assessable from the tree**: the skill governs how a session
  behaves (how plans are presented, how an owner gate is run). Assess it
  from the record if one exists (`git log`, the tracker, transcripts) and
  say which; otherwise list it here, not under "does not apply".

Decide from the description's own "Use this skill when" and "Not for"
text and from the repository's facts. When unsure, it applies.

## 4. Conformance, per applicable skill

1. Read the skill's `SKILL.md` in full, and a reference only when a rule
   points to it.
2. Take its rules from its own text: the Definition of done, Checklist or
   Review section first, then rules stated as must, never, always, and the
   rows of its tables. Skip advice with no observable result.
3. If the skill ships a checker (a `scripts/` directory), run it against
   the repository without installing it, from the source, and record every
   line. A checker that needs a base ref gets the default branch.
4. For each rule, one verdict with evidence:

| Verdict | Means | Evidence required |
|---|---|---|
| conforms | the rule holds | `path:line`, or the command and its output |
| gap | the rule asks for something that is absent | where it would be, and the search that found nothing |
| deviation | something is present and differs from the rule | `path:line` here, and `skill/file:line` of the rule |
| deliberate | a deviation the project recorded on purpose | the decision record or instruction line that says so |
| not checked | could not be decided | what it would take |

5. A vendored copy older than the source is compared twice: the
   repository against the vendored text (was it following what it had),
   and the vendored text against the source (what it has not yet
   received). Only the first is the repository's deviation; the second is
   one row, "skills behind by N releases", with what changed.

A gatherer returns facts and proposed verdicts; the session confirms every
gap and deviation by reopening its evidence before it goes in the report
(section 4 of the skill). One gatherer takes a group of about ten
applicable skills, grouped as the source's README groups them.

## 5. Order what is lacking

Rank gaps and deviations in this order, then by size (small first):

1. the gate can be bypassed or weakened, or a secret, credential or
   trust-boundary rule is broken;
2. a rule the skills say must be a check is held by nothing;
3. a contract, document or lock that has drifted from the code;
4. a missing practice whose need the project's stated purpose implies;
5. everything else.

A row is "lacking" only if a skill asks for it and the project's purpose
needs it. Size as `backlog-batches` sizes items.

## 6. The report

Fixed. Same headings, same order, every time, so two reports can be
compared. Written to a scratch location or published the way the harness
shares documents; never into the repository.

```markdown
# Skills assessment: <repository> at <commit>

Assessed <date> against skills at <source commit or tag> (<N> skills).
Assess-only: nothing in the repository was changed.

## Answer
<One paragraph: the state in a sentence, how many skills apply, how many
conform fully, the three things most lacking.>

## Current state
<The table of section 1, filled.>

## Conformance
| Skill | Applies | Conforms | Gaps | Deviations | Worst finding |
|---|---|---|---|---|---|
<one row per applicable skill, counts of rules>

## Findings
<Ranked as section 5. One row each.>
| # | Skill | Verdict | Finding | Evidence | Rule | Fix, size |
|---|---|---|---|---|---|---|

## Checked and sound
<Rules that hold, by skill, with one evidence each.>

## Does not apply
| Skill | Why | Evidence |
|---|---|---|

## Not assessable from the tree
| Skill | What would be needed |
|---|---|

## What is lacking, in order
<Numbered. Each: what, which findings it closes, size. At most ten.>

## Not checked
<What was skipped and what it would take.>
```

## Gotchas

- Marking a skill "does not apply" because the repository does not follow
  it. Applicability is about what the repository is, not what it does.
- A gap reported from the vendored copy's absence. A repository that never
  vendored a skill can still conform to it, and one that vendored it can
  still deviate.
- Treating every sentence of a skill as a rule. A rule has an observable
  result in the tree or the record.
- Reporting the skills' own faults here. A rule that looks wrong for this
  repository goes in the library lens, as evidence for changing the skill.
