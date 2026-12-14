# LR897: Apply low-memory stripes to actual append-log bytes

LR894 shows a mechanism on structured pins; LR895 rejects ordinary
curl archive/member transfer; LR896 verifies real Go checksum log
partial tiles and prices constructed append prefixes. Now build
those exact bytes into genuine durable ZeroS3 pins and run the same
full verification code over the actual stored pieces. Replay both
the known append-cohort order and ordinary digest-sorted order at
128 KiB and 1 MiB of checked-piece pool. Compare conventional
serial, single-slot and eight-slot stripes, duplicate serial and
a deliberately conservative small-pool prefix-cue gate.

The cue may select stripes only if all participating records exceed
the pool and at least half have an aligned first-piece peer.
Charge cue reads, compare all independent whole SHA results, and
report exact storage entries and total allocations separately.
No persisted catalog, format, or default change.
