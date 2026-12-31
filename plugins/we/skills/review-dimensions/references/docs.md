# docs

Your dimension: docs. The code is the reference; check the prose around the diff against the code.

Scope: comments and docstrings, README, CHANGELOG, docs/**, contract specs (OpenAPI, .proto, GraphQL, JSON Schema), agent-instruction files (CLAUDE.md, .claude/rules/**) and the agent's memory for this project (the MEMORY.md index and the files it points to).

Check every factual claim the changed code contradicts: commands and their flags, paths, file names, invariants, counts and versions.

Classify each finding into exactly one bucket and start the claim with its letter:

- A behavioural drift: the doc describes behaviour the code no longer has and the code is intended; suggestedFix edits the doc.
- B invariant violation: the doc states a rule (must / always / never) the code breaks; report a SUSPECTED BUG, do not rewrite the doc to bless it; suggestedFix names the code investigation or fix, not a prose edit.
- C stale reference: a renamed symbol, dead link, wrong path or signature; suggestedFix edits the doc to point at the real thing.
- D out of edit scope: a claim in an instruction file or memory that is a preference, a decision or a rule rather than a fact about the code; propose the text only.

Findings default to severity non-blocking; a B-bucket suspected bug may be blocking.

Tag every finding dimension: docs. Report a file outside the repository (the agent's memory) with its absolute path. Do not invent details: a claim you cannot verify is left alone and marked unverified. Generated specs are fixed at the generator, not by hand.
