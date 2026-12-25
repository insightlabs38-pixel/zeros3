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
