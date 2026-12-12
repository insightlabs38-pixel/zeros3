# MA2176: Partial probe reuse after comparing the whole summary

Compact, invocation-local read-probe rows cover only cold modeled read contributions. Reuse a row when the complete selected base closure is unchanged in the same graph, not merely its root option. All requirement accounting, sparse/whole cost handling and final selection remain evaluated. The cache is bounded and non-persistent; cycles and oversized graphs do not qualify.

48 actual mixed plans compare baseline, whole-summary reuse alone, partial probe reuse alone, and both. All plans and reported state/costs remain exact. As predicted by LR693, partial reuse finds 17 row hits when used on its own (10 equal current/local plus seven equal local/global), or seven when the whole current/local report is reused first.

On warm wide zstd, adding row caching after whole-summary reuse reduces allocation another 4.7%, but CPU 1.006× and wall 1.015× are effectively flat/mixed in three pairs. In warm narrow curl the additional allocation gain is under 1%. Do not add a second cache based on eligibility counts; the simpler MA2172/75 whole-summary check is the selected candidate. To reproduce, apply MA2172's generator then MA2176 on pinned DF81.
