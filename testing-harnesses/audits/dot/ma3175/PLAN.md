# MA3175 · Actual snapshot session retention vs signed describe cost

MA3171 cut the session charge by 48 bytes per row but measured one
new escaping string allocation per lookup. Compare stock, compact and
the same-code stock control in fresh Go processes. Each uses four
real signed restore sessions over a 32,768-entry paged snapshot with
a synthetic namespace and 96 distinct, actual stored manifests. Warm
one disposable session before the count. Force GC and directly measure
live Go heap with and without those sessions; account separately for
allocated bytes per index and live reported charge. Verify all present
and missing signed responses against full fresh proof. Timing is a
test on one local transport; no extrapolation to production RSS or
archive throughput. No change to session count/budget or default.
