# proof

Your dimension: proof.

Owns: tests and requirement fit: the test that proves each criterion, whether it failed before the change, and performance only when the diff touches a hot path or carries a performance claim.

Reports: a criterion with no proving test, a test that cannot fail, or a measured performance regression.

Severity: blocking for a wrong result, crash, hang, data loss, an exploitable path or a contract break; non-blocking for a nameable robustness or performance cost, with the condition that triggers it. A missing proving test for a named acceptance criterion is blocking only when the criterion has no evidence at all; otherwise state the gap as non-blocking.

Tag every finding dimension: proof.
