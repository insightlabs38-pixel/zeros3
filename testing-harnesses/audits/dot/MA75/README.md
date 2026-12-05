# MA75: position and reuse authenticated ZN7 windows

DF39 `a87a40f2`, contiguous lines 106991–108194: ZW1 model gap codec,
ordinary whole-file and range decode, and the work queue. The tested patch
also touches the adjacent payload-position, gap accounting and directory
helpers; they are dependencies, not covered again as a contiguous audit.
No wire changes. [Reproduction](REPRO.md).

## Findings

- **Repeated directory walks.** A 32,768-window RAW stress record spent
  66.34 ms serving a 256 KiB range. Selecting the covering window indices and
  using one payload prefix plus an ordered cursor reduced that to 2.32 ms;
  a first-window 64 B read was 24.8 to 1.12 us. Range output and checksums
  matched in every compared case. Sparse 64-window payload checkpoints and
  a 32-tensor gap-position checkpoint list additionally bound a late
  lookup. These are parser-owned memory, not wire additions, and are omitted
  for small tables. The object-level table avoids adding a slice to each
  small tensor. A late gap still must be decoded and authenticated in full.
- **Whole streaming.** Passing the validated cursor with the job avoids
  recalculating earlier window sizes for every window. Recycle only jobs whose
  ordered wait and write have both ended. Direct stored-mode output skips
  a second buffer; each window and final file SHA are still required. In the
  32,768-window single-worker stress test: 492 to 22.5 ms and 6.87 MB to
  about 43 KB allocated. The standalone RAW buffer change saved memory,
  but did not fix directory time by itself.
- **Model gap codec.** Its actual caller uses one worker and owns immutable
  memory. In that case fuse hashing and anchor scan without reading the
  source twice or staging the anchor lists. Size target scratch to the
  bytes that exist. Combined 4 KiB gap allocation 10.33 MB to 246 KB;
  64 KiB 17.48 to 2.46 MB; 1 MiB 41.17 to 12.33 MB. Ten gap record hashes
  and reconstructed byte strings are identical. Wider record table lengths
  and writer feasibility are checked before buffer allocation or output.
- **Cancellation and accounting.** A canceled range queued behind a full
  global token pool now returns without waiting for an unrelated reader.
  Concurrent failures no longer share a concrete-typed atomic slot.
  Single-worker nested token behavior is intentionally unchanged. Successful
  gap ReaderAt bytes now count in whole and range stats; bytes and proofs
  do not change. Example fixture: 2,048 whole bytes reported before versus
  2,149 after and expected (101 were omitted gap bytes).

## Scope of measurements

Compared native compressed and stored windows, ordinary float model encoding,
false/true cancellation controls, corrupt window refusal, short writes and
stream ordering. Tiny windows and many tensors are stress fixtures, not a
claim about the typical model layout. Report separate ordinary-sized window
lanes; numbers from ReaderAt are logical payload and not disk throughput.
Caching of exposed buffers is not used to bypass digest proofs. Direct
full-window range output is private until the operation succeeds;
cache internal counters represent actual cache accesses and can differ,
although the fixture's checked range output and window/payload counts match.

The ordinary-size 64 x 256 KiB stored-window control reduced single-worker
allocation from 33.60 to 1.09 MB (22.2 to 13.1 ms on this host). A 23 B
read near the end of the 32,768-window stress table moved from 47.4 to
1.17 us; the separate 32,768-tensor late-read case was 108.6 to 1.57 us.
The eight-window normally encoded float artifact matched the entire stock
archive SHA-256, as did the ten gap records. See
[measurements](raw/medians.tsv), [exact comparison](raw/differential.txt),
and [engine tests](raw/native-final.txt).

Seven focused tests passed with the race detector, including cancellation,
concurrent errors, whole-output scratch ownership and boundary proofs. Nine
ordinary engine checks passed, including model history, verification,
quantized derivation, retained dependencies, wire fidelity and range work.
A single-file standard-library build and go vet passed.
