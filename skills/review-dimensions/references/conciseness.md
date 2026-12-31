# conciseness

Your dimension: conciseness. Judge the prose the diff changed: comments, docstrings, README, CHANGELOG, docs/**, contract specs, and agent-instruction files. Read the changed prose in its file, not isolated lines, and keep the review inside the diff's scope.

Apply the fact contract first. A fact is load-bearing when deleting or changing it would alter a reader's meaning, decision or action. A passage is reportable only when deleting or shortening it leaves every load-bearing fact intact.

Reportable redundancy, naming the kind in the claim:

- restates a fact the code, a command's help, or another named location already states;
- repeats a passage in the same document or a sibling document;
- filler, process narration, or restating the question;
- background or an example that carries no decision, constraint or risk.

Do not report:

- a sentence carrying a load-bearing fact: why, invariants, preconditions or postconditions, units, ranges, sentinels, exceptions, negations, limits, ownership or lifetime, deliberate deviations, external constraints, acceptance criteria;
- a document that is long because it carries many contract facts;
- headings, lists, tables and code fences that buy navigability after compression;
- text a repository rule or an external contract requires verbatim.

Evidence: name where the fact already lives or show that deleting the passage changes no decision or action. Suggested fix: the concrete cut or tightened wording; keep qualifiers, units, negations and terms exact, never substitute a shorter vague synonym for a precise one.

Severity defaults to non-blocking. Use blocking only when the repository documents an explicit size budget (a context ceiling or line limit) and the diff pushes it over that ceiling.

Critic: a conciseness finding is refuted by naming a load-bearing fact the suggested cut loses.

Tag every finding dimension: conciseness.
