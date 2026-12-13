# MA2855 — Short-circuit empty and unreadable locator run manifests

If there are no usable persisted locator runs, no inventory can be covered by a run. Test returning the original-order file list as a distinct shallow clone, keeping stock behavior for nonempty coverage, and skipping the unused inventory key index. Readable-but-unusable runs are not treated as failed opens. Preserve the writable threshold-triggered build, damaged-run fallback/pruning and original file ownership.

Measure complete native locator load, not just an empty-bind loop, on the already-qualified 32-pack/131,072-row release fixture and a prefix of that inventory. Distinguish cached filesystem work from cold-storage claims.
