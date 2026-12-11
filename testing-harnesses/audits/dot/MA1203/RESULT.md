# MA1203: fixed disk-slot frame reduces allocation on actual signed fills

**Advance the allocation change on its own.** 624 exact signed responses
through cold two-client archive reads and restarted 4 KiB revisits,
six alternating pairs each with a 32 MiB or disabled disk cache.
Full cold reads used precisely 3 GETs and 7,526,651 bytes in every
arm. With disk enabled, both wrote the same 460 slots and every
warm persisted revisit fetched zero bytes. Disabled cache retained
identical wire bytes/requests and wrote no slots.

Cold enabled median cumulative allocation fell from 50.1 to 41.7 MB,
six of six matched pairs improved (paired median 0.798×; one pair
essentially tied); allocation counts fell 6.8% paired median. Warm and
disabled controls did not show that allocation gain. Cold enabled CPU
and wall medians favored the frame but full ranges crossed parity; no
throughput claim. Before/after Go stack readings do not measure peak.
See MA1197 for the much larger isolated slot-kernel saving and exact
slot fingerprints. Preserve stock fallback for wider test page sizes.
