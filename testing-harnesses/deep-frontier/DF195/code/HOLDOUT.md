# Held-out set, fixed before its fetch

Families: the `hold` rows of collections.tsv, chosen by name; none was used in this part's development. Engine: the commit that adds this file, against the pin 63e85fbd.
Lab: DF168's scheduler on a moved clock (bld.sh there), every object read back, deep verify. A release a week. `pin` and `new` with the optimizer on; `packs` is the pin with it off.
Mixes, 90 days and 30 quiet ones, two interleaved runs an arm: h-kept (chartjs gwapi datefns svelte dts msgpack cffi, all kept), h-win (the same, three releases kept). Alone, 60 and 20 days, one run: each family.
Reads: ranges.sh on the kept stores of h-kept, all caches empty and with the packs' reference pages in memory.

Expected, new against pin:
1. h-kept and h-win: maintenance CPU at most 0.75, bytes written at most 0.80, mean and end store at most 1.03.
2. Each family alone: end and mean at most 1.05.
3. Families that outgrow a pack (lcss, babel, mdn, biome): end within 5%, CPU at most 1.10.
4. Wheels (msgpack, cffi): end at most 1.01.
5. Reads of h-kept: 4 KiB with reference pages in memory, p50 no worse; all caches empty, mean at most 1.15.
Nothing is tuned after the first run.

## Second set

The first set missed bounds 2 and 3 for one family, babel (end 1.17): what a member adds was judged by its size alone. The rule then got its second number (16 KiB a member) with the first set as
development data. The `hold2` rows were chosen by name and committed with that engine before their fetch.
Mixes h2-kept and h2-win of hljs istio tnode jquery cyto rpds pyyaml; plotly mathjs monaco parcel alone and every family alone. Same lab, days, arms and runs; same five bounds, with plotly, mathjs, monaco and parcel for
bound 3 and rpds and pyyaml for bound 4. Nothing is tuned after it; what it misses is reported.
