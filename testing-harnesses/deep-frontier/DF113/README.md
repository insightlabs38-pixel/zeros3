# DF113: Parquet range execution (Snappy fragments, nested columns, Zstd checkpoints)

Owner chain: df113-a9e504b776c1 (expired 03:35Z, usage limit) then recovery df113r-dc838112eaf8. The original
prompt was not recoverable; scope was rebuilt from STATE, commits and the DF112/DF113 assignment.
Candidate: research/df113 (see STATE). Engine changes (zeros3.go, all measured on the lab unless marked):

- Snappy fragment directories and positioned page bodies (recipe flag 0x10): a range read decodes
  only the pages it touches. Kind-10 sparse price refit to measured page-decode CPU (rgReplayParquet, Fixed
  1650 us + 0.026 us/B); whole reads keep the per-record price. Dev selections unchanged (raw/read-refit).
- Repeated (nested) columns native (flag 0x20, level symbols rep*(MaxDef+1)+def; store fence pqext covers both
  extensions, ExportAuthorityClosureFor refuses them to a peer without the feature). d-papers list columns:
  archive plan 44.0 -> 34.4 MB (raw/nested; nested data in d-posts is ~fully novel, no gain there).
- Zstd pages resume at block checkpoints carried in the fragment directory: 4 KiB p50 hg-issues-polars 32.9 -> 12.2 ms, duck-zstd
  95.2 -> 24.4 ms (raw/zstd/micro.txt). Held-out plans unchanged.
- DELTA_BINARY_PACKED stays an opaque column-chunk fallback (decision, raw/dbp): no default writer in the census
  (pyarrow 26, polars 2.2, duckdb 2.0 default) emits it; DuckDB V2 does for non-dict INT64. On a 6-version
  d-blogs DuckDB V2 history DBP is 306 KB of 7.85 MB; native DBP could save at most 255 KB (3.3% of logical),
  and a DBP chunk is already about deflate(plain). Fallback is per chunk; ranges on v0/v5 exact.

Held-out lifecycle (measured, raw/lifecycle). h-issues = open-source-metrics/issues, 5 keys x 5 commits
(manifest with sha256); hg-* are labeled generated rewrites of it (DuckDB zstd, Polars). Small stores never
reach the 8 MiB segment seal or pack batch floor, so lab overrides (DF113_SEALMIN_KIB / DF113_PACKMIN_KIB=256)
give the steady state; without them dead CDC data is never reclaimed and allocation grows after optimize.

    family (logical MB)   policy   put MB  converged MB  plan-cache MB  data MB  forms
    h-issues (13.68)      default  6.91    4.65          2.19           2.47     delta 20
    h-issues              archive  6.91    4.78          2.40           2.38     delta 20
    h-issues              strong   6.91    5.11          3.29           1.82     delta 20 + splice 8
    hg-duck-zstd (6.10)   default  3.90    3.30          1.11           2.18     delta 19
    hg-polars (6.96)      default  4.46    3.92          1.21           2.72     delta 18

Serving default selects only deltas on held-out Parquet (no rep-parquet; norep is byte-identical, nodelta
selects nothing). Strong (splice over delta, the DF112 incumbent component layer applied to Parquet files) is
26% smaller in data but 4 KiB warm p50 217 us vs 17 us and whole warm 5.6 ms vs 0.7 ms (raw/lifecycle/
heldout-read.tsv), so the default is right. The persistent plan cache is 30-45% of converged allocation on
these small stores; it is counted in allocated bytes here.

Recovered: TestAuthorityDF113Store (native authority suite at integration: it forces reps over CDC-held objects;
transfer with/without pqext, replan, delete+reclaim+reopen, 8 concurrent ranged readers under a 64 KiB cache)
PASS 4.4 s, race 47.7 s; go test -run TestDF113 on the candidate ok 20.5 s.
Integration (with DF112): the parsed Parquet recipe is kept through DF112's repDerivedOf, charged its
retained size (parsed once per read instead of twice before); 4 KiB warm p50 -12..14%, CPU -18%, whole and
64 KiB unchanged within noise (raw/integration). TestDF113RecipeCache: hits, eviction, Expand, damage, race.
Code: code/ (lab files build with tags df113lab df113pq; fetch113.py DF113_UNTIL cutoff, gen113.py writers).
