# MA3195 · Reuse the optimizer plan-cache inflater

Standalone patch for DF95/96 owner `e2a62797` (engine
`f116e8fe`), stamped candidate
`98a29663a15c14ff411c0cce3b933b8880fb34dc`. Use this component
independently rather than stacking generated producer stamps.

Successful cache reads reuse DEFLATE workspace; clear the compressed
input reference when returning a reader. Frame validation, decoded
limit, error/eviction behavior, producer writer bytes, and disk
format stay unchanged. Warm graph evidence belongs to
[MA3191](../ma3191/README.md): 35–37% less allocation on curl and
libarchive, with identical plans and hit counts. No cold-read or
whole optimization timing claim from this qualification.

11 focused and 11 race top-level groups passed. Both lanes checked
288 exact decodes with concurrent reuse, original exact/apply,
incremental, damage, restart and eviction checks, and DF96 writer
identity. Short mode skipped the larger DF28 checks. Both Linux
builds and exact forward and inverse passed. MA3196 runs the non-short
upgrade, retention, scoped and simulated space checks separately.
