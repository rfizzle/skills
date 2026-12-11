# testguard: configuration, wiring and limits

`scripts/testguard/` in this skill. A project that vendors the skill with
the sync script gets it at `scripts/testguard/`, hashed in the lock file
like the other checkers; it is never edited in a project.

## What it reports

| Key | Fails when, against the merge base |
|---|---|
| `deleted-test-file:<path>` | a test file is gone and its tests appear in no other file |
| `removed-test:<path>` | a named test is gone from the file and was not added elsewhere (a move or a file rename is not a removal) |
| `new-skip:<path>` | the file has more skip, expected-failure, todo or focus (`.only`) markers |
| `fewer-assertions:<path>` | the file has fewer assertions and so does the change as a whole |
| `lowered-floor:<path>` | a number in a `floor` file went down, or its key went away |
| `raised-ceiling:<path>` | a number in a `ceiling` file went up, or its key went away |
| `protected-path:<path>` | the path matches a `protect` line and was added, changed, renamed or deleted |

Comments are dropped before counting, so a test or assertion commented out
counts as removed. Untracked files are included.

## Configuration

`testguard.conf` at the repository root, one directive per line:

```text
# the gate and its thresholds
protect Makefile
protect mk/**
protect .github/**
protect .githooks/**
protect .golangci.yml
protect scripts/coverage-baseline.env
# oracles
protect **/testdata/golden/**
protect **/__snapshots__/**
protect internal/**/*test/**
# thresholds: lower is weaker / higher is weaker
floor   scripts/coverage-baseline.env
ceiling .golangci.yml
# test files the defaults do not recognise, and project assertion helpers
test    e2e/**/*.ts
assert  \bmustEqual\(
```

- A glob with no slash matches a base name at any depth; `**` matches any
  number of directories; a trailing slash means everything beneath.
- Test files by default: `*_test.go`, `test_*.py`, `*_test.py`, and
  `*.test.*` or `*.spec.*` for JavaScript and TypeScript.
- `floor` and `ceiling` read every `KEY=number`, `key: number` and
  `"key": number` line. A key that repeats is numbered by order. A file
  that mixes floors and ceilings is listed under the kind most of its
  numbers are, and protected, so the rest still need a person.
- The file is read **from the merge base**. A new line takes effect once it
  has landed; the change that adds it is itself a `protected-path` finding
  for a person to approve. The first time, when the base has no file, the
  working copy is used and a note is printed.
- `testguard.conf` and `scripts/testguard/**` are always protected.
- An unknown directive is an error, so a misspelt `protect` cannot
  silently protect nothing.

## Wiring

```make
.PHONY: testguard
testguard: ## Fail when tests or the gate are weaker than the merge base
	@go run ./scripts/testguard $(if $(BASE),-base $(BASE))
```

Put it in the fast gate and in `ci`. In CI the checkout needs the base
branch's history (`fetch-depth: 0`, or a fetch of the base ref): without a
merge base the program exits 2.

## Approval

The only way past a finding is its key in `TESTGUARD_APPROVED` (or
`-approved`), comma-separated; a glob such as
`protected-path:testdata/golden/**` approves a group. The variable must come
from something the change's author cannot do:

- a label that only maintainers may apply, read by the workflow from the
  event and passed to the step; or
- a comment by a code owner in a fixed form, read through the API by the
  workflow; or
- an approvals file on the default branch (not the change's branch) that a
  person commits.

Never from a commit trailer, a file in the diff, or the pull request body:
an agent writes all three. Local runs leave the variable unset; a person
who has decided to accept a finding approves it in CI, where it is
recorded.

The update bot's dependency changes, and the skills bump that re-vendors
this program, can be approved by rule in the
workflow (the actor is the bot and the diff touches only the manifest and
lockfile), which is the same judgement the auto-merge rule already makes.

## What it cannot see

State these where the check is described, so nobody takes green for more
than it is:

- an assertion replaced by a weaker one (`== 3` to `!= 0`), or an expected
  value changed to match wrong output in a file that is not protected;
- a row removed from a table of cases, or a subtest removed;
- assertions added elsewhere in the same change to offset a removal;
- assertions hidden in project helpers, unless an `assert` line names them;
- code that special-cases the test's inputs. Only a held-out case or a
  reader catches that.

It is a tripwire for the cheap moves. Test strength is measured by breaking
the code and watching the tests (`verification-layers`, mutation testing).

## Changing the program

Edit it in the skills repository, with a test per behaviour
(`go test ./agent-guardrails/...`); each finding kind has a case in
`TestCheck`, and the fail-closed paths have their own tests. A new language
is a `lang` value: patterns for test names, assertions and skip markers.
