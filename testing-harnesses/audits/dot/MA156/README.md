# MA156: actual cold dictionary pricing and regret

The incumbent estimates savings on admitted first-block LZRC streams,
not the final stored pack. Dressing those same probes with exact
one-block framing and the correct DEFLATE ceiling did not change any
winners. The larger error was which parts of mixed-size records it
sampled, and discarding a wide candidate that had a poor first-block
estimate.

Rank the top two cheap candidates, keep the widest separately,
include no dictionary, and price six complete records across stable
size groups. Against the smallest verified pack among tested
candidates, aggregate regret fell 15,038→902 B across six packs and
4,486→1,219 B on four further eligible packs. One all-noise case did
not reach either selector. Added median scoring cost was ~100 ms and
~91 ms before extra source reads, respectively.

The reusable audit-only patch wrote 16,555 fewer bytes across ten
verified staged batches (~0.71% overall), but one service-log pack
grew 331 B and one database pack grew 1,219 B. The native DF23
recode fixture improved 1,561,222→1,495,684 B; remote 4 KiB span
geometry remained unchanged in its test. No preferred-engine change.

Exact reusable cost code also proved that an unprimed DEFLATE floor
can be priced once per sample, preserving every measured stored
length while reducing scorer allocation ~25%. Bypassing output
assembly in length-only trials gave mixed timing and almost no
allocation improvement beyond that floor; kept as experimental
code only.
