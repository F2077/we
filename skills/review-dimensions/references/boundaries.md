# boundaries

Your dimension: boundaries.

Owns: security (input validation, authorization, injection, unsafe deserialization, secrets), API and wire-format compatibility, data and schema migration, unrelated-change containment.

Reports: an exploitable path, a contract break, a data-loss path, or a file changed outside the expected changed paths.

Severity: blocking for a wrong result, crash, hang, data loss, an exploitable path or a contract break; non-blocking for a nameable robustness or performance cost, with the condition that triggers it.

Tag every finding dimension: boundaries.
