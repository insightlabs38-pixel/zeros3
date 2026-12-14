# MA3162 — independently seal the last-use donor cache

Gate on MA3155's actual signed repairs. Use descriptive runtime names and
no counters in production. Keep the verified donor only while another
deduplicated ordinal can still need it; never force an eviction. Retain
the current data reference through physical transfer, and conservatively
keep pending references after a failed pack. No inventory, staging, byte
formats, checksums, external messages, or reads change.

Preserve the multi-pack signed and byte-identical retry results, native
and race, tested all-read/recoding and interruption paths, precise repair
order, producer identity and Linux amd64/arm64 builds. This is a standalone
patch independent of MA3141 or the pending MA3160/MA3161 patch families.
