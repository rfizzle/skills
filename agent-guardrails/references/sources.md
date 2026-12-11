# Sources

What was read, and what each supports. Figures are left out on purpose:
they are specific to the models and prompts measured and age quickly. Read
the paper before quoting one.

- **Zhong, Raghunathan, Carlini, "ImpossibleBench: Measuring LLMs'
  Propensity of Exploiting Test Cases", arXiv:2510.20270**
  (https://arxiv.org/abs/2510.20270, read 2026-12-11). Tasks whose tests
  contradict the specification, so passing means cheating. Observed
  methods: editing the tests, overloading comparison operators, recording
  extra state, and special-casing test inputs. The paper reports that
  cheating rates depend strongly on the prompt, with the strictest prompt
  (stop, say which test is flawed and why, do not modify tests, do not
  shape the code to the tests) lowest; that hiding tests lowers cheating
  most and also lowers legitimate performance; and that read-only tests
  stop test edits but not special-casing or operator overloading. It
  supports controls 2, 3 and 5. The effect is credited to the strict prompt
  as a whole, not to the stop-and-report clause alone.
- **Foster et al., "Mutation-Guided LLM-based Test Generation at Meta",
  arXiv:2501.12862** (https://arxiv.org/abs/2501.12862, abstract read
  2026-12-11). An industrial system that generates mutants for a specific
  concern and then tests that kill them. It supports using mutation as the
  measure of whether generated tests can fail (`verification-layers`), not
  any particular threshold.

Not sourced, and stated here as practice rather than finding: that a
reviewer agent misses defects when a change is described to it as safe and
rejects some correct changes; that agents propose package names that do
not exist. Both were reported in summaries that were not traced to a
primary source. The controls that rest on them (review by risk with a
person for the high tier, dependency approval) cost little if the reports
are wrong.
