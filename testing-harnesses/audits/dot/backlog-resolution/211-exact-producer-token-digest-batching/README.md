# 211: batch exact source producer token digest

**Accepted independent native patch.** D50-I8 asks to reduce optimizer producer-source guard cost without weakening the guard. Exact owner DF143 f668c49236441474132e17cf0bc7d65d3a42db9d, base engine 3d05fc612d4e227357a8d0bd4158ee6c2b34d80a, candidate/replay 0efd45d202a454640b608d44697daeedfdd952fe.

The compiled guard hashes the Go token stream with generated producer blocks omitted, scanner errors refusing a digest, and normalized semicolons. This patch retains that exact scanner, token serialization, cryptographic SHA-256 output and the original adjacent-marker splice corner case. It clones the source once rather than forcing a new full copy for each removed generated block, and sends the same concatenated serialized token bytes to SHA-256 in 64KiB batches. Original source bytes never mutated. No substitution of raw-source hashes, weaker checksum, executable trust rule, or producer-cache identity change.

Same-process comparison to the exact stock function in the retained test. Five alternating repetitions each of actual exact owner source (6.2MiB) and candidate compiled embedded source, matched digest across both implementations. Median:

| Input | Stock wall ms | Candidate ms | Stock allocated B | Candidate allocated B |
|---|---:|---:|---:|---:|
| owner | 90.182 | 73.678 | 27,591,072 | 19,780,160 |
| compiled embedded | 86.779 | 75.272 | 27,591,472 | 19,780,560 |

Wall -13.3–18.3%, allocated bytes -28.3%. This is a once-per-process guard, not every request. Exact ordinary checks on nine inputs including original source, embedded source, comment-only edit, adjacent generated markers, malformed Go, explicit semicolons, Unicode, a large literal and missing marker. Inputs remain byte-identical after both functions. Focused race tests for all exact controls and four simultaneous callers sharing source bytes (eight full digest calls) pass. Owner producer identity regeneration with compiled candidate and exact byte replay pass. Existing cache/producer semantics unchanged.

Reproduce on exact owner file with native.patch and retained fixture, ZEROS3_LZRC131_ROOT containing base143/zeros3.go. Run TestBacklogIdentity211Exact and TestBacklogIdentity211Costs, and -race TestBacklogIdentity211(Exact|Concurrent). Initial ordinary measurement occurred before adding the additional race-only test, existing cases unchanged. No full-suite or strict retire-all claim.
