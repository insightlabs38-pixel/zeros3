# LR830 · Compact exact names in the incremental loose-file inventory

[Tiny Pointer Hash Tables, PVLDB 2026](https://arxiv.org/abs/2607.28892)
shows why encoding immutable information separately from mutable
references can reduce hash overhead.
[Sphinx, PVLDB 2025](https://www.vldb.org/pvldb/vol18/p4424-maghrebi.pdf)
makes the same memory/lookup trade-off explicit and only
distinguishes installed keys without retaining them directly.
Unlike either proposal, ZeroS3 must enumerate the exact digest
to construct a filesystem path. No fingerprint or perfect-hash
answer is treated as the whole key.

Keep the shard byte implicit and every 31-byte suffix exact in
a sorted base, with deleted bits and a small mutable delta.
Rotate on DF92's existing schedule; explicit scans replace
all bases. 192 deterministic simulated passes across eight
uniform/skewed and 0.1–20% churn conditions matched the current
map inventory's exact names, accounting for pending publications,
revivals, observed deletes, and not-yet-discovered external files.

At 112k the median modeled canonical memory is 47%, 51%, or
80% of the reported 67 byte/file map rate at 0.1%, 2%, or 20%
churn, respectively. The high-churn worst case was 87%; overlay
cost narrows the margin. This is a data-layout model calibrated
to upstream's fixture, not measured Go heap or throughput.
[MA2974](../ma2974/PLAN.md) tests native post-GC memory and scan
cost separately. Opaque paths, fresh lstat, and final deletion
eligibility are unchanged. Run `python3 lr830/replay.py`.
