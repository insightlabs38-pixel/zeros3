# MA4468: actual high-cardinality Bloom gap stress case
The LR1074 small fixtures stayed inline in MA4464. Generate two genuine
40k-row Parquet objects with wide high-cardinality dictionaries and more
Bloom bytes than the inline threshold. Sign and verify every native full
filter and 64-byte probe plus the whole object, ordinary and race.
Use real stored recipe members to measure potential whole-frame overread;
do not claim measured backend bytes or infer workload prevalence.
