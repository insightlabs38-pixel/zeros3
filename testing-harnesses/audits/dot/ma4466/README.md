# MA4466: capacity dominates repeat bytes on this trace
Same 27-range signed physical replay, higher-delay emulator; additional
32 and 64 MiB memory budgets, two orders and both adaptive floors.
At 32 MiB ordinary repeat coverage was ~1.7–2.7 MB and no robust floor
winner; at 64 MiB every ordinary/race case fetched exactly the 77,407,484
unique source bytes, no repeat overlap, despite 629 evictions. This
contrasts with MA4462 at 16 MiB. All signed output exact. Larger
cache impact here is evidence against changing the floor solely from
the 16 MiB result, not a general recommendation to raise cache memory.
