# F53 ideas beyond this audit

1. **Choose the staged-record proof by what the CPU does fast.** `stagedTagOf` (GMAC) runs at 10 GB/s here and at 110 MB/s
   with AES-NI and PCLMULQDQ masked: then slower than the SHA-256 pass it replaced (363 MB/s without SHA-NI). A one-time
   measurement at start could pick tags or `packVerifyRaw` for raw packs; both prove the same bytes. Needs a real
   AES-less target (arm64 without crypto extensions, e.g. Cortex-A72 boards) before it is worth code.
2. **Lifetime labels from family cadence, not origin.** The X1 model shows placement by what the engine knows when it
   writes (ingest, maintenance, metadata) never beats one stream, while true remaining lifetime reaches WA 1.00 where one
   stream has 1.11-1.26. A predictor from a key family's version cadence (DF27 dirty families, DF129 lifetime economics)
   could be scored on the same trace before any FDP or ZNS work; ZNS also needs repack to choose victims by zone.
3. **Scrub cursor by medium age.** With 0002 a scrub reads the device; packs written longest ago are the ones whose sectors
   have gone unread longest. Ordering the scrub (and the online check) by last medium read instead of by name or random
   spread would bound the age of unverified bytes, as ZFS does by birth time.
