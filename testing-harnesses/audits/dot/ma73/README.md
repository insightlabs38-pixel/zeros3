# MA73: framed delta cost and windowed scratch

Audit of DF39 `a87a40f2`, contiguous `zeros3.go` lines 103053–105113. The
selected code is [a tested patch](patches/final.patch) on `audit/dot`, not a
change to the production engine or format. [Reproduction](REPRO.md).

## Findings

- **Framing estimate:** 64 128-KiB COPYs give 542 raw program bytes. The old
  estimator labeled 632 B a hard ceiling, but its exact modeled envelope
  oracle and independent raw framing calculation both returned 945 B. The
  corrected estimate returns 1,073 B. It accounts for per-frame metadata, the
  count varint and first-use base widths. This is an upper bound on this
  oracle's model for internally consistent ops, not a physical store bound.
  The point estimate keeps its historical clamp, and all 72 scores matched.
- **Oracle memory:** the 1-MiB mixed case cost exactly 353,335 B both ways;
  avoiding the unused full program reduced allocator traffic from 2,359,626
  to 173,214 B/op (36 to 15 allocations). Literal-only and COPY-only lanes also
  improved. First-use order, unsigned-varint widths and stop heuristic did not
  change; borrowing one complete small literal avoids a synchronous copy.
- **One-worker index:** tested stable ordered slots, digest and anchor I/O at
  seven sizes. On 3 MiB random data: unknown-digest input 6,291,486 B via six
  ReaderAt calls to 3,145,758 B via three, 6.43 MB to 2.11 MB allocated.
  Production supplies the known digest: no additional input-byte saving on
  that path, but the same random case fell from 5.38 MB to 2.11 MB allocated.
  Repetitive and executable holdouts showed the same allocation direction.
  Timings varied, especially hot ZW3 paths; these are not latency guarantees.
- **Read scratch:** a 511 B range in a short final frame uses 17,032–17,664
  allocated B vs 139,912–140,544. Base and program bytes are unchanged; the
  entire covering frame is still authenticated. Valid empty reads allocate
  zero vs 131,120 B. Early, full-size and cross-frame requests are controls,
  and retain their scratch/reads. Caller-owned scratch follows the same bound.
- **Writer:** the synthetic 64 KiB target under a 4 MiB frame budget drops from
  about 4.41 MB to 0.21–0.33 MB allocated depending on mode, a codec result
  rather than a normal authority-migration target size (default cutoff 32 MiB).
  Exact segment-body capacity cuts the 704 KiB ZW2 case from 1.47 to 1.27 MB
  allocated. All nine native records are byte-identical under the selected
  changes. Writer admission now rejects unrepresentable frame/segment counts
  before I/O instead of emitting a record the reader refuses.
- **Page queue:** keep replacement order in a ring to reuse FIFO slots as well
  as page buffers. Use exact page read counts and byte results to distinguish
  this from LRU or changes in retention. At eight slots and 4,096 identical
  page reads, queue traffic fell from 131,401 to 65,992 B/op and 598 to 14
  allocations. At 256 slots allocation was 2.20 to 2.14 MB. No broader policy
  change selected.

## Scope and alternatives

Read the complete estimator, in-memory matcher and windowed encoder/decoder
slice, including LZRC recode, page-view seek behavior, and production planner
calls. No wire/data layout, SHA, checked base identity, matcher ranking, or
recode policy is relaxed. In-memory anchor layouts already explored in
LR35/LR38/LR41 were not repeated. Earliest frame proof remains a hard cost for
small cold reads. Large memory/throughput claims require separate measurements
on the actual object-backed path and machine, not B/op alone. See [next work](NEXT.md).

## Qualification

- Native ZW1/2/3 across three input families, 48 independent framing cases,
  seven index-boundary cases, 72 unchanged scores, eight focused race tests.
- Six ordinary engine tests include ZW3 exact recode, malformed-program
  refusal, ENOSPC, the windowed lifecycle, ZW2 ablation, archive
  closure/import/reopen, repair, prune and replanning. All passed.
- A real file-backed 35.66 MB input above the authority cutoff used production
  frame tuning. Both variants produced identical 8,819 B records (35 frames),
  whole-object digest and non-aligned tail bytes. The repeated-base fixture
  read 160.24 MB of logical source during encode, excluding 35.66 MB of index
  reads. Those bytes did not improve; this 4.49x ratio is a concrete follow-up
  target for duplicate-match work, not a general production statistic.
- [Interleaved allocation and I/O receipts](raw/medians.tsv); [native selected](raw/native-selected.txt);
  [ordinary authority](raw/native-authority.txt); [race](raw/race-selected.txt);
  [real-file comparison](raw/disk-final.txt).
- The standard-library single-file build and go vet passed. The standalone
  patch reconstructs the reviewed candidate exactly.
