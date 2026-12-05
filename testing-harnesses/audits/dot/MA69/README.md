# MA69: Less copying and tighter exact executable reads

**Verdict: EFFECTIVE for heap and positioned code ranges.** This audit covers DF39's reversible executable normalization (98,532–99,475). All nine supported Go ELF/PE fixtures kept the same canonical body SHA, recipe ID, original digests and exact range bytes. The complete representation format is unchanged.

| Tested lane | Stock | Candidate |
|---|---:|---:|
| Normalize linked ELF, allocations/op | 2.03 MB | 0.154 MB |
| Normalize stripped PE, allocations/op | 2.07 MB | 0.148 MB |
| Normalize gofmt holdout, allocations/op | 3.71 MB | 0.297 MB |
| Build and prove gofmt, composed allocations/op | 16.78 MB | 9.06 MB |
| Native early-restart 4 KiB code read | 65,541 body bytes | 4,621 body bytes |
| Gofmt cold unit table parse | 248,597 B | 174,868 B |
| Gofmt whole decode scratch, already clipped on both | 3.18 MB | 1.05 MB |
| Unsupported ARM64 ELF construction attempt | 1,639,048 source bytes | 588 source bytes |

- **Staging:** write the canonical image and its separately serialized function table without allocating a second whole image. On its own, this saved 2.18 MB on linked ELF and 4.11 MB on gofmt. Composed whole-build timing was mixed on gofmt; the reliable gain is allocation.
- **Normalization:** small original-byte halo instead of cloning each code section; exact streamed restart construction instead of storing every rewritten span; remove a redundant address-dedup map and avoid collision-map probes for ordinary untagged pointer data. The final normalization group ran faster in all three sampled local medians and preserved the native digests. Initial streaming failed a dense saturated-restart oracle; only the corrected version is recommended.
- **Ranges and load:** end the last code-replay window at the requested output plus a bounded lookahead, retaining its original restart. Early accesses benefit most; a 4 KiB request 58 KiB past the restart still reads about 63.5 KB. Raw and pointer range semantics stay intact. Omit the unused ordered-unit copy at cold load. Reused whole-read scratch needs less allocation, not reliably less elapsed time on the holdout.
- **Unsupported controls:** known incompatible machine/ELF class is cheap to reject. The AMD64 C control still needs full inspection to establish the lack of a Go table, and the new header check adds 64 bytes there. The prefix optimization is narrow, not a universal parse shortcut.

**Storage control:** existing normalization's native delta envelopes were 103,915→78,338 B for linked ELF and 130,255→107,686 B for linked PE. Stripped ELF was 96,543→96,773 B and stripped PE 124,477→124,314 B. Current and candidate normalization produced identical envelope digests. The B9 native authority experiment selected six representations; this round does not claim new durable savings.

**Qualification:** native exact reads and the restart oracle, B9 executable normalization, rejection, authority apply/reclaim/reopen, and window-cache tests passed. Targeted normalization and range race tests, single-file vet/build, and clean patch application all passed. The first B9 invocation skipped fixture creation due to VCS stamping in scratch; the isolated harness rerun performed the tests without skips. No full root suite or production changes.

[Method](METHOD.md) · [Reproduction](REPRODUCE.md) · [Staging patch](patches/stage.patch) · [Clipped reads](patches/clip.patch) · [Restart patch](patches/restart.patch) · [Next](NEXT.md)
