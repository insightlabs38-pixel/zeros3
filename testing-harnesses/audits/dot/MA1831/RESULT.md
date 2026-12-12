# MA1831: Reviewed DF79 storage carry portfolio

One patch against read-only DF79 close `22ab85f50dd6e1d7c6a92a99bb0d6b90ff62caf1`,
engine blob `5823528b8c2670ef6a7b602fae92f91b3bad5fd9`. Combine MA1808's guarded
ready-shard read path, writer ownership and bounded ranking/planning with
MA1821's scoped offline copy workspace, MA1824's provably empty outside-copy
shortcut, MA1826's writer-independent final verification scratch, and
MA1827's resident locator merge arena. This replaces overlapping component
patches, not an additional layer on top of them. It excludes experimental
borrowed staging windows and all predicted-expiry policies.

The combined patch reapplied with zero fuzz and reproduced the tested
source byte-for-byte. Twelve focused tests and eleven race tests passed,
including exact signed range/whole-read controls, live-set and durable read
checks, multi-output staging and locator duplicates; producer sums remained
unchanged with one regenerated source-stamp block. Both Linux amd64 and
arm64 builds passed. Tests are scoped; the full suite did not run.

Component benches measured separately do not predict the performance of
the bundle. All ordinary fallback paths, integrity checks, pack framing,
sync/publication ordering, and candidate source/staging caps are retained.
See the project portfolio index for the individual experimental receipts.
