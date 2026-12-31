# Stack work to amortize preflight

`pr-preflight.md` is expensive: the build/test/vet/validate checks, the conformance
suite, the docs-drift sweep, the bump-and-stamp, the workflow-script check, and up to
five plugin-dev reviewer rounds.
A task split into several pull requests pays that cost once per request.

Prefer one pull request with stacked work over several requests for one task:

- Keep the task on one branch. Land its stages as logically separate commits
  (for example core flow first, auxiliary facilities on top) so a reviewer can
  read them in order, but open a single pull request and run preflight once on
  the combined result.
- When stages are large enough to want their own branch, stack the branches
  (each based on the previous) and still culminate in one pull request to the
  default branch, so preflight runs once on the top of the stack.
- The issue stays one per task; it closes after the single merge, not per stage.

Split into separate pull requests only when a stage must ship before the next
exists (an independent release, a dependency another task needs), and accept the
extra preflight cost then.
