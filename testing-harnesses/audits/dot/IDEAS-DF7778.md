# DF77/78 investigation notes

- **I77-01: Skip the unused prefix wait on an extra full-object checksum.** MA1636 already isolates the valid CRC32C path while keeping SHA-256 reuse. Next: signed reopened checks on the production patch, focused race and both Linux builds. Preserve checksum, presence and journal checks.
- **I77-02: Avoid a second key reconstruction during checkpoint adoption.** Existing per-page structural and payload checks decode the same rows separately. A valid trial may share the traversal, but must retain all row checks and error priority. Separately price bucket-run counting; compare one bucket, many buckets and history.
- **I77-03: Plan Pareto-wise under a true replacement-write budget.** LR538's single physical gain cost extra writes, so leave it out of automatic selection. Use matched stock-cutoff copies and reject an alleged storage gain if it spends more replacement bytes than its comparator.
- **I77-04: Page prefix elision.** LR539 modeled 0.44–1.86% on normal release keys, too little to justify another format. Only reconsider for measured large checkpoints dominated by substantially longer, shared deployment prefixes.

- **I77-05: Reduce allocation in validated transaction-unit scans.** MA1644 measured reusable same-key verification and owner comparison scratch; MA1646 qualifies it. Keep full SHA-256 HMAC and exact comparison. MA1643 makes segment record-list growth and full-digest fallback the next local targets.
- **I77-06: Bound the read amplification of coalescing.** LR541 shows lower predicted file calls but a 32–48% byte increase under the optimistic plan. Measure real file ranges, bytes and CPU before recommending a reader change.
