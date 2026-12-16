# MA4276: original ordinary run stopped on fixture parity

All 32 dry observations compared exact selection, benefit probe bytes
and the public result fields. Both apply arms generated the same data
replacement pack ID, wrote 5,566,825 bytes of data packs, and reclaimed
28,618,366 bytes in the repack receipt. Signed reopen checks passed before
the final comparison. The run did not pass: independently generated
start stores had a 4 KiB ext4 allocation difference for the same input
pack, and apply produced different manifest-only pack IDs. Do not draw
any timing, ext4 effect, or whole-stage qualification claim from it.

Retest missing successful ordinary and race receipts only, cloning
the same sealed immutable start store into both apply arms. Preserve
the strong comparison of content identities and meaningful plan counters,
and record ext4 accounting as an outcome, not a hidden assumption about
the allocator. Earlier qualified standalone MA4260 is unaffected.
