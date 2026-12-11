# MA1208: qualified independent fixed disk-slot write frame

**Selected for lower allocation, not faster remote I/O.** A writes-only
change formats stock page-size slot bytes in a fixed local frame before
the same pwrite. The general heap path remains for wider page sizes.
No cache eviction, admission, read, wire, CRC or producer-key change.

Eight focused groups passed normally and under race, including
104 signed cold/persisted/disabled disk replies each, exact 16/32 KiB
frames and short tails, offload/read/recall/collect, and persisted hits,
eviction, torn write, ordinary corruption recovery and producer identity.
Linux amd64 and arm64 builds passed; arm64 wasn't executed.

The standalone DF69/70 patch reapplies with zero fuzz to the pinned source.
MA1203 measured ~50.1 → 41.7 MB cumulative cold allocation with exact
writes and remote bytes; CPU and wall ranges crossed parity. Does not
contain MA1196/1201 admission experiments or MA1204 probe reuse.
