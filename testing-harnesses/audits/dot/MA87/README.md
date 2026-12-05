# MA87: Exact SST footer, metadata and recipe parsing

**EFFECTIVE.** Reviewed DF40 71441eebdf2d614abc7c912fd19a150460d65c1b lines 124266–125530, with named cross-anchors in the metadata walker and native bridge. [Retained patch](patches/qualified-after-ma86.patch) stacks on the qualified MA86 source. No new wire format, integrity limit, runtime dependency or engine-branch change.

| Measured case | Before → after |
|---|---:|
| Known versioned footer, ten actual RocksDB/Pebble files | 2 calls / 61 bytes → 1 call / 53 bytes |
| Open 4.31 MB Go-source SST, 1,077 blocks | 330,896 → 170,307 B/op; 1,210 → 244 allocs/op |
| Open 2.49 MB Go-source SST, 618 blocks | 222,896 → 113,076 B/op; 869 → 197 allocs/op |
| SQLite-source compressed recipe, 456 blocks | 485,880 → 124,448 B/op; 15 → 6 allocs/op |
| Open small RocksDB LZ4 | 30,081 → 27,705 B/op; 169 → 138 allocs/op |

- **Footer and checksums.** A known-format suffix uses one read, with the original magic-first retry on short/fragmented reads. Legacy/truncated behavior and unsupported Pebble v7 stay unchanged. CRC32C hashes the exact same payload and compression-type byte without a second hash operation. No isolated CRC timing claim.
- **Recipes.** The native split parser checks exact wire-equivalent length and digest count, then borrows the immutable member list. It does not copy the joined recipe or a second digest array. It checks stored roles and still verifies actual component bytes. Bounded list sizing avoids tiny growth allocations. Marshalling the borrowed form preserves exact bytes **and** digest byte accounting.
- **Metadata.** The first pass validates all records and restarts without keys or layout allocations. The second pass visits keys and physical restart markers directly, with no temporary map. No callback observes a valid-looking prefix of a rejected block. A one-pass descriptor alternative was faster in some runs but retained more scratch: +3,008 B for small LZ4 vs baseline when isolated. Keep it independent.
- **Trailer rewalk not retained.** At 8,192 records it saved 8,192 B and one allocation, but measured paired median time was 1.071× with alternating kinds and 1.003× with one kind. Its wall-time range was noisy; it needs a native dataset to justify adopting it.
- **Qualification.** Ten matching full table/footer receipts (seven original supported plus one unsupported and two newly generated from a 24,000-record public source stream). 21 exact native artifact cases; 75 bridge ranges; 12 signed responses after reopening three objects. Exact input error classes checked locally; race checks, standalone build, vet and zero-fuzz patch application verified. The benchmark build labeled twopass matches the final path apart from Marshal byte-accounting correction, which is exercised by the race qualification and is outside the timed calls.
- **Interpretation.** Five alternating core-pinned warm trials. Paired median open at 0.46×/0.43× for large fragments, but some runs inverted substantially. Treat allocation and read counts as strong, timing as directional. Heap figures are cumulative allocations, not RSS; no end-to-end deployment speed claim.

[Reproduction](code/run.sh), [timings and paired ranges](raw/summary.tsv), [native qualification and patch check](raw/exact.txt.gz), [raw repetitions](raw/timed.txt.gz). LR52 prices columnar metadata/verified slice replay before MA88 starts Parquet analysis.
