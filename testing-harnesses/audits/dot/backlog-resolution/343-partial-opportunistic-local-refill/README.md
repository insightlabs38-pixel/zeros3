# 343 — partial local refill economics and pack fragmentation
F36-I001/I004, follow-up to unit341 complete refill. Exact DF147 owner source de6605d6d733d87d1abbf3f839be305e9b36b86d. Actual matched native managed loopback remote, identical32 real ELF roots/alternating16 deleted + pruned, prior registered backup protection, physical native pack cleaning, exact backup verification, release and collect. Already-owned local payloads cover 25/50/75% of 16 surviving roots; native exact manifest SHA geometry verifies all data, actual local cold same-tier stage/publish, zero remote reads during refill. Baseline0% and full100% from actual matched341; partial intermediate arms are new separate trials. Native repack threshold90, no automatic ingest change, all current roots exact reopened and deep.

| refill share | local added pack | clean GET count | response bytes | final remote bytes | new payload count | refill+clean wall |
|---:|---:|---:|---:|---:|---:|---:|
|0% (341)|0|33|1952728|787790|1|2.430s|
|25%|199388|28|1754475|799321|2|2.641s|
|50%|394245|21|1507489|802436|2|2.634s|
|75%|597877|13|1130478|798004|2|2.231s|
|100% (341)|787790|2|802669|787790|1|refill wall not recorded|

Actual GET reduction 10.2%,22.8%,42.1% partial; extra final remote bytes11,531/14,646/10,214 (+1.5%,1.9%,1.3%) and two not one payload objects. All old source objects remain protected while backup live, native verify/release/collect correct; full exact surviving bytes. Partial refill does not always reduce total local wall, startup stage can be high and host timings noise. No single utilization/coverage default.

Primary literature: Vrable, Savage, Voelker, Cumulus FAST 2009, sections4.2 and5.3 at https://www.usenix.org/legacy/events/fast09/tech/full_papers/vrable/vrable_html/index.html. They mark low-utilization segments expired then upload still-needed local data during later backups; economic thresholds depend on retention and relative bandwidth/storage/request prices. Their historical dollar figures are not current provider prices, and their per-file matching differs from ZeroS3 global digest closure.

For an actual operator-supplied price sheet, benefit of partial over baseline is (GET saved bytes * retrieval/egress byte price + GET request savings * price) minus (extra PUT bytes * upload price + extra PUT request count * price + extra final remote byte-months * storage price + pre-rewrite temporary local/remote placement costs + CPU). Per-row measured net transfer savings after extra upload are186722/430593/812036 B for25/50/75%, against extra final storage11531/14646/10214 B. If symmetric transport price and no requests or CPU, byte-month break-even ratios are16.2/29.4/79.5 times transport-to-monthly-storage ratio. Real pricing differs by direction, minimum object size/duration and retained backup lifetime, so never use these idealized ratios as universal default. Need trace-based arrival and exact owner-bound, bounded verified incoming-piece admission before native expiry policy. No reduced verification or deletion protection.
