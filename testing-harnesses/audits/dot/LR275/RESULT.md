# LR275: history-first shortlist does not improve these two native delta fixtures

**Complete, negative under the stated fixture contract.** The experiment ran against canonical MA541 using the native bottom-16 features, delta matcher, exact framed byte accounting and independent byte replay. Four revisions each of genuine curl and Lua tar archives; sampled/held-out targets are unseen content with lineage and a sketch candidate. At most eight unique candidates per policy. 401 eligible targets, 3,419 distinct target/candidate programs across the policies.

| Family | Targets | Prior/same-release baseline slots | Direct B | Stock-like B | Newest path slot | All older path slots | Older sketch first |
|---|---:|---:|---:|---:|---:|---:|---:|
| curl | 372 | 2,210 / 537 | 1,138,833 | 115,265 | 115,265 | 115,265 | 115,286 |
| Lua holdout | 29 | 127 / 14 | 234,577 | 5,777 | 5,777 | 5,777 | 5,777 |

Neither path reservation finds a single lower-cost target. History-first sketch ranking loses 21 B on one curl target (371 ties). The scoring baseline already includes older peers in most slots, unlike the first-matching-base baseline in Cross-Backup First. This does not refute the paper for inline multi-version backups or show that archive retention or post-prune locality are free.

Do not change planner ranking here. To revisit, first find a measured population where same-release boilerplate dominates the existing shortlist and an otherwise eligible older base lies outside it. Independently gate cold dependency, durable graph applicability, survivor bytes and end-to-end planner cost. Scope is extracted source files with overlap, not native container wire bytes, other object types, or full-store data reduction. See [preregistration](PLAN.md), [paper access](SOURCES.md), [partitioned results](summary.tsv) and raw [exact program receipts](rank.log.gz.b64) (base64 then gzip).
