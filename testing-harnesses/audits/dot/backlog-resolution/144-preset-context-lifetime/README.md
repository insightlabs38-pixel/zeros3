# 144: Lifetime-aware preset contexts and scrub feasibility

D47-I1/I2/I6; held negative for general adoption. Actual owner DF139 `8c8941471b643db3f833a6246fb3f0795041c396`, engine `93e4d6b121baf1c85a95bea369802a5ec3e09c7c`. Eight real public LogHub 2k logs (Apache, HDFS dev; BGL, Hadoop, Linux, OpenSSH, Spark, Zookeeper holdout), 168–376 unique 1KiB chunks/cohort. Native exact independent and ordinary staged default versus explicitly built native preset pack (two contexts, actual prepared DEFLATE when shorter, original native verify of every payload). Forced preset arms intentionally bypass the *economic selection* for measurement, not any integrity check. Actual default now often selects reference pages/records, and therefore remains a necessary comparator.

Placement-time experiment: deterministic every fifth chunk marked historical, all others current. Digest-even training sample, same actual native COVER budget 16 KiB, all roots versus known-current-only. Controlled chronological churn removes history in epoch 1 and further current cohorts at every epoch until 8. This models known class at placement rather than predicting future removals; no actual production workload-history inference. For every epoch, existing native exact context coverage is evaluated. No carry proof is changed.

| Log | Default native bytes | Forced all-root preset | Forced current-only preset |
|---|---:|---:|---:|
| Apache | 38,689 | 56,511 | 56,576 |
| HDFS | 93,929 | 109,282 | 109,854 |
| BGL | 124,201 | 118,475 | 119,553 |
| Hadoop | 57,048 | 84,635 | 86,066 |
| Linux | 49,487 | 66,871 | 66,853 |
| OpenSSH | 42,041 | 69,212 | 68,793 |
| Spark | 47,964 | 64,109 | 64,027 |
| Zookeeper | 50,647 | 76,918 | 76,996 |

Current-only changes initial preset pack bytes by -0.61% to +1.69%. All-root contexts survive zero of eight subsequent epochs in all eight cohorts; current-only contexts survive first history removal in all eight but no additional epoch. So known-current training helps a narrow transition, not routine long-lived churn; stronger distribution/d-mer selection and actual workload liveness are still untested.

For each 120 originally refused context/epoch instances, replace only positions without coverage marks by zero or by deterministic bytes from a surviving record, then require both complete existing coverage AND every retained preset decode identical before native pack construction. Zero: zero instances pass all retained stream checks, zero pass full coverage. Live fill: 14 instances pass full coverage, zero pass all retained stream checks. Neither creates a viable replacement in any refused instance. Even short uncovered spans can be essential to old encoded streams; no proof relaxation or new representation plumbing warranted. All compatible candidates are independently decoded; no mutation of source/published packs. Native exact verification receipts on accepted fixture versions in raw. Coverage failure here is a conservative existing predicate, not proof of a specific privacy issue. Scrubbing strategy restricted to these two simple replacement rules; exact dependency-aware reformulation remains distinct.

D47-I5 separate static disposition: verified decode+content hash cannot prove deterministic recompress byte equality. Keep existing physical proof. D47-I6 uncovered run measurements retained; no relaxation of coverage rules.

Reproduce with exact owner and Go 1.27; copy test, set ZEROS3_CONTEXT144_ROOT to LogHub root with data and hold-data according to source.sha256, run `go test zeros3.go zeros3_backlog_context144_test.go -run '^TestBacklogContext144$' -v`. All eight pass. No native patch, no cumulative work.

Second exact pass adds the D47-I6 run-length observation: 28/120 existing refusals have every uncovered run shorter than the 16-byte cover window. Every corresponding zero/live-fill scrub still has at least one nonidentical retained stream. This establishes an actual small-run refusal population, not a false-refusal population. Both complete test runs retained.
