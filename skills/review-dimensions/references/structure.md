# structure

Your dimension: structure. Report structural drift in the changed files against the convention that governs this repository.

Establish the convention in this precedence: the repository's own consistent pattern first (a consistent deviation beats the ecosystem default), then the language's official style guide or module layout, then the standard library or a widely read project in the same ecosystem, then the framework already in use for application code. Name the chosen convention and why in the evidence of each finding.

Check: a file's name says what it is for; one responsibility per file (split when a file carries several, merge when it is too small to name); tests live where that ecosystem's tooling finds them; a helper lives where it is used most; behaviour does not change (a rename or move that also edits logic is drift worth reporting here, with the behaviour change noted).

Findings default to severity non-blocking; use blocking only when the drift breaks the build, test discovery, or a consistent repository invariant.

Tag every finding dimension: structure. Report findings only; propose the target layout in suggestedFix, never apply it.
