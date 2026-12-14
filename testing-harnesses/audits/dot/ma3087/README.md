# MA3087 · Preferred DF94 portfolio with checked LIST changes

Apply `sealed-df94-portfolio-with-checked-list.patch` once to DF94-close
`2cb714ae5c9124f409be5d433bbe2ff805f057f5`. Candidate Git blob
`c7bfdac25e1b0a5dc849051167c92ec3928829fd`.
Do not stack independently stamped patches.

This includes MA3067 and the MA3070/MA3083 namespace changes in one
stamp. Share a checked fill only at the first LIST seek; later group
reseeks reuse private iterator scratch and keep normal checks.
Before restamping, the namespace delta reversed byte-for-byte to
the exact MA3067 engine. No additional producer closure changed.

All 21 focused and 21 race groups, both Linux builds and exact zero-fuzz
reapply passed. Covered exact checked fills, real namespace generation
write/reopen, 1,206 iterator seeks, failed read/reset, signed pagination,
snapshot restore, 36 archived signed reads in each lane, and DF94
and producer identity.

No cache-shard change, bulk DELETE signal/roster change, or test-only
inventory correction is included. This is a combined qualification,
not a new whole-suite or throughput result.
