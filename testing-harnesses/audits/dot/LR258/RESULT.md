# LR258: cleaning later trades space for isolated write wins
**Verdict: no engine policy change.** In [DisCoGC, FAST26, §§3.1, 4.2, 5](https://www.usenix.org/system/files/fast26-bian.pdf), reducing recopy and retaining stale bytes are separate costs; its design reclaims stale ranges with discard as well as compaction. [ScaleLFS, FAST25, §4](https://www.usenix.org/system/files/fast25-ha.pdf) instead restructures the concurrent victim selection path. Neither study's device effects or safety assumptions transfer to this single-copy model. We test the narrower scheduling question without discarding pack fragments or changing layout order.

Two versions of the same released workloads (native whole archive and file-local), 54 matched layouts each and five online schedules: immediate, every two/three ingests, and triggers at dead payload exceeding 10%/25% of live payload. Both sides pay identical-method terminal cleanup to remove all stale records; old/new bytes coexist at each rewrite. Immediate prefix results are asserted equal to LR254 on every grid cell.

* All delayed schedules have median write change approximately zero in each workload. Whole archives never save even 0.4% of writes.
* The best file-local two-step cell (serial, keep2, 2MiB, 25% victim threshold) cuts total writes **25,548,658 → 22,580,869 B**, but peak staging rises **17,721,464 → 21,232,741 B** (+19.8%). Root visits 100 → 92. Peak expired residency grows from ~0.50 MiB to 3.71 MiB (527,407 → 3,892,504 B). This is not comparable capacity.
* Ten-percent slack has no median effect. Its best cell saves 1.09% writes with no peak growth, but accumulates more expired bytes across ticks. Its worst writes increase 12.61%. The extra terminal collection prevents a false gain from deferred debt.
* Exact live digests at the common endpoint in all 540 cells. No real media, hole punching, archive closure, or data erasure claims; do not change explicit prune or capacity semantics.

[Code](deferred_cleaning.py) · [Summary grid](raw/summary.tsv) · [Receipt hashes](raw/receipts.sha256). Replay with `PYTHONPATH=../LR254 python3 deferred_cleaning.py records.jsonl`.
