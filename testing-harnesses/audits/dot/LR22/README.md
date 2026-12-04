# LR22 | Physical recovery after Merkle resection
**Verdict: PROMISING before an already-planned pack rewrite; do not schedule standalone resection by default.** Frozen DF37 `d168103a`, normal local storage only. Production code is unchanged. The tested harness reuses LR21's proof-checked replacement, not a new file format.

| 24-revision family | Allocated bytes after default repack, control → resection | Matched disk saving | Extra application bytes written, vs same repack |
|---|---:|---:|---:|
| ZeroS3 bridge | 3,719,168 → 3,334,144 | 385,024 / 10.4% | +205,941 |
| Redis bridge | 733,184 → 528,384 | 204,800 / 27.9% | −206,052 |
| jq holdout | 225,280 → 159,744 | 65,536 / 29.1% | −67,901 |

- All arms started from the same byte-for-byte clone after native prune and GC. Four independent ext4 constructions each gave the same allocated block result at the default 50% live threshold; small compressed byte differences did not change any footprint.
- In Redis and jq, resection alone **added** 65,536 B and 16,384 B. GC could not reclaim the now-dead members of a still-live pack. Native repack omitted those members and wrote 449 and 163 fewer records respectively. For ZeroS3 the default repack copied the same 10 records either way: the extra saving came from sparse loose-file allocations reaped by GC.
- The preregistered jq held-out storage and gross write screens passed (29.1% and 1.64 bytes written per extra byte freed). Redis missed that conservative gross limit at 2.33×, despite writing fewer bytes than its paired ordinary repack. This is not a cross-family default recommendation. Raising the threshold to 100% yielded no extra Redis/jq savings, but increased ZeroS3’s matched saving to 704,512 B at materially higher gross work.
- Two real owner-maintenance passes confirmed the hard source-byte budget. A 1 MiB pass never chose the only eligible mixed pack, so Redis/jq grew by their newly written metadata; 8 MiB sufficed for Redis/jq, 16 MiB for ZeroS3. Repeated small passes do not split a pack. At successful budgets, the second pass was a no-op.
- Every treated and control arm reopened cleanly, proved the surviving Merkle identity and exact normal CDC and signed forced-representation bytes, and did not serve the deleted key. A snapshot preserved a non-current Merkle root through GC, repack and restart, including 224 chunk IDs shared with the pre-resection root.

Seven full primary studies informed the separation of logical liveness from relocation, the matched normal-GC controls, and staged-write cost accounting. See [sources](SOURCES.md), [method](METHOD.md), [reproduction](REPRODUCE.md), [frozen plan](PLAN.md), [byte table](raw/results.tsv), and [tested code](code/). See [qualification](QUALIFICATION.md). The small authentic corpora use real Git directory records transformed into Merkle snapshots, not entire project contents or vendor storage trace traffic.

**Handoff:** price reclaim for the actual eligible source packs and expected next maintenance budget before replacing a root. Prefer a shared maintenance epoch when the pack was already going to be rewritten. Requalify multiple aged snapshots, multiple write/prune epochs and peak local stage allowance before running publication and maintenance together. Do not reuse these measurements for storage-device write amplification, online concurrent root mutation or remote object accounting.
