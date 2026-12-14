# MA3212 · Attribute remaining point-proof allocations by actual shape

On the clean MA3209 engine, a pinned 4.53 MB curl archive and ten
actual curl delta roots were profiled independently. Every delta
had a physical base reference. All 250 pin and 2,500 delta proofs
were authoritative and exact; live outputs remained byte-identical.
TotalAlloc was 38,622,016 B for the pin lane and 18,712,016 B for
the delta lane. These different object shapes are not a speed
comparison.

Sampled pin attribution ranked record decode first, then path/stat
work and converting binary digest references to hex strings. Pin
reference formatting, assembly and flattening accounted for about
6.8 MB sampled. The delta lane was dominated by body graph loads
and traversal, around 13.3 MB cumulative in the walker. Profiling
output itself appears in the stack snapshots, especially the
smaller delta total; use TotalAlloc for the actual loop totals.

Test the narrow pin case first: a fresh verified pin with no bases
can check the binary digests directly, without constructing textual
references or a graph walk that only visits that one record. Keep
the same ordered checks and use the existing traversal for any
delta, representation or nonconforming shape.
