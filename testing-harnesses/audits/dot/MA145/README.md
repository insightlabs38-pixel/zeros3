# MA145: discard-only general CAS proof

**EFFECTIVE. Select packed plus loose streaming.** General repack and deep Verify need proof, not returned bytes. Keep their copy-selection code shared with returning CAS reads. A proof reaches MA144's bounded packed scratch only for eligible widths; a loose proof hashes a bounded stream, then still observes any in-flight publisher and rereads after its claim releases. No hash or proof is skipped. Loose/packed ranking, duplicate fallback, retired visibility, trace hooks and segment rotation behavior remain unchanged.

| Workload | Allocated, MA144 | Allocated, selected | Median wall ratio |
|---|---:|---:|---:|
| Native check, 384 warm local records | 28.50 MB | 0.34 MB | 0.30× |
| Native check, 384 truly loose records | 28.81 MB | 0.49 MB | 0.34× |
| Full deep Verify, 48 physically loose objects | 3.39 MB | 1.47 MB | 0.75× |
| Full deep Verify, 48 physically segmented objects | 4.54 MB | 2.64 MB | 0.93× |
| Full deep Verify, 12 larger packed ingests | 33.83 MB | 21.07 MB | 0.77× |

Medians of 24 initial or 36 confirmed-layout samples per variant. Matched reports are byte-identical across every sampled layout, as are four full authenticated loopback reports over eight stub packs and 135 digests. Whole-object and physical pack verifiers still prove all of their original data. Packed-only preserved as attribution: it does not reduce loose hashing allocations.

Ordinary returning-read same-binary controls (12 pairs each) had unchanged allocated bytes within runtime noise; paired median wall was 1.042× loose / 1.012× packed. This is not a serving-latency guarantee. Scoped proof budgets and record format do not change; loose streaming adds at most one 32 KiB holder per worker and the packed scratch uses MA144's cap.

Ten focused ordinary cases passed (including media recovery, in-flight publication, seal/read concurrency and repack crash convergence). 14 focused race executions plus vet and standalone build passed. Full suite not run; no real public S3 operation. Main/root sources unchanged on the audit branch.

Next: LR88 separates already-known physical read grouping in deep Verify from adaptive point-read prefetch. Count issued reads and fetched bytes independently; isolate failed-record fallback within a grouped read.
