# MA167 qualification

Five targeted native top-level cases passed, and those five passed under
race (1.311 s), covering bounded retention, missing rotated leaf, grouped
replay, golden and existing damage refusal. External-archive signed test
skipped because its optional corpus was absent. A new self-contained real
signed J2 paged upload/replay/list/complete/GET passed under race (5.249 s).
The direct multi-leaf control confirms later scratch reads do not alter
previous refs. All valid native reopen and concurrency comparisons matched
exact refs. Exact reapply and standalone vet/build passed. No full-suite
or network filesystem performance claim.
