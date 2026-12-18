# Object LIST implementation follow-up during the combined LIST gate

Pinned accepted engine 29cc8cf35699c785e6064cea8ec57a14580d544b.
No new native timings while the standard combined gate owns the lock.

1. Stable continuation storage: ListObjectsV2 converts each returned key
   to a durable string, then copies it again into a re-used byte slice
   for lastConsumedKey. Group materialization likewise duplicates the
   converted prefix into lastGroup and last. Use the already-owned result
   strings for both cursors. Do not borrow the view's mutable key bytes.
   Test 1000 long UTF-8 keys with escaped XML, mixed directories, leading
   byte-prefix ranges, empty pages, and both stock token types.
2. Wide flat result sizing rather than index work: exact bucket count can
   be a capacity hint only where prefix/delimiter/marker are empty. Preserve
   empty nil slices and decode errors by allocating on first successful
   row, cap at 1000 for direct Store calls, and never use count to select
   rows or to prove truncation. Compare dense against small/empty, mixed
   near the cap and concurrent writers. Price this separately from stable
   continuation storage to avoid hiding small regressions.
3. Zero-page namespace view: nsObjectView reports ns.damaged before it
   snapshots or acquires existing generations; ListObjectsV2 exits on
   nonpositive max immediately after acquiring the view, without using
   any iterator values. A narrower early exit must preserve the same
   bucket and ns.damaged checks under s.mu, original pre-lock group edge
   behavior, and the exact signed XML. Test historical reopen and
   a damaged-state error explicitly before considering a carry.
4. CLI ListVersions copies and sorts the history slice under s.mu. Its
   only observed production caller is CLI history; lower priority than
   S3 listing. Confirm object/history snapshots are immutable after their
   clone before considering an unlock-before-sort or an ordered fast path.
Independent source edits in object-list-arm.py (stable, presize, zero).
Work only in isolated copies. No default claim or concurrent timing. In
the zero path, explicit s.ns.damaged includes errStoreClosed, so preserve
it even when the visible bucket exists. In the stable-key arm, lastGroup
and last consume only the owned response string, never a view buffer;
code conversion equality still needs compiler allocation evidence.

Literature branch (not code): [RocksDB's June 2026 tombstone
conversion](https://rocksdb.org/blog/2026/06/22/range-tombstone-conversion.html)
requires visibility across every layer for interval skips. In ZeroS3,
nsView.next merges base + frozen + current before suppressing a dead
object; overlay adjacency alone is not proof that all middle base keys
are dead. A future experiment should first count merged dead runs and
their per-list time on prune/delete-heavy prefixes, with a snapshot held
and disjoint resurrections. Do not create range markers or modify GC.
[PostgreSQL loose index
scan](https://wiki.postgresql.org/wiki/Loose_indexscan) illustrates the
seek-versus-advance trade-off already present in grouped Object LIST.
Price the existing eight-fold threshold against directory fanout and
base-page availability; never fast-skip merely based on a key prefix
histogram unless all visibility/authentication rules still hold.

Source check: nsObjectView snapshots call nsOverlay.snapshot → seal +
epoch increment; the next writer copies the touched block because the
snapshot can outlive the lock. A zero page does not use the iterator
but currently causes that same copy-on-write transition. Direct proof
should verify epoch unchanged while still rejecting ns.damaged and
stale/missing buckets, and recheck ordinary LIST under short writes.

Separate defensive correctness candidate: the only caller of nsView.seek
is grouped ListObjectsV2. nsView.next can return a current row while
its one-row base advance fails; the grouped seek then replaces v.base
and may discard its pending error. Preserve the already-observed error
at the cursor seek boundary. This is a static finding only so far;
use a benign internal sentinel unit test (not malformed data or external
traffic) and ordinary grouped exact replies. Do not change unrelated
early-return semantics on pages that did not call seek. Scope the
fix independently of perf probes and publish only after handwritten
reference and focused/race/combined-evidence rules.

Independent comparator microaudit: nsCmpBS is a scalar byte loop used in
base page selection, restart seeks, overlay merges and continuation
filtering; long shared UTF-8 byte prefixes are realistic. Compare safe Go
bytes.Compare, strings.Compare, direct lexical operators and cmp.Compare
to the incumbent. Do not import unsafe or assume a nonescaping cast does
not copy. compare-probe.go.txt fixes ordering oracle across binary/non-
ASCII prefixes and isolates 24/1,024-byte cases; check allocations,
assembly/escape report and end-to-end durable positive/missing listing
before any adoption.
Prepared zero-writer-epoch_test.go.txt for follow-up after first screen:
fresh clone of the committed baseline per arm, alternate one empty LIST
per durable new object, observe overlay epoch transitions and heap
allocation; writer p95 and disk variability are supporting data, not
the proof of avoiding unnecessary snapshots.
First Object LIST screen is noisy under runner contention. All three
arms matched 18 signed XML hashes against the same committed fixture.
Provisional allocation: stable last strings remove about 1,536 B/op
from 700-byte-key pages, independent of page size, but small-page
timings disagree. Wide pre-size removes ~34.8 KiB on stock flat 1,000
rows but has no trusted wall-time win yet. Zero-page call is much
smaller (first reading ~78 ns and 10 B, control ~677 ns and 1138 B);
the exact epoch check establishes the eliminated snapshot, and real
writers still need their paired follow-up. Finish brackets before verdict.
Comparator first evidence: bytes.Compare / strings.Compare / generic cmp
variants copy a 1024-byte key (one allocation), direct string relational
comparisons allocate zero. Direct tied-1000-byte ~19ns vs scalar
~589–1024ns in early timings. Short and first-mismatch overhead, reverse
mismatch and equal cases still matter. Prepared nscompare-direct.py and
nscompare-end-to-end.go.txt for committed/reopened point hits/misses and
128-row continuation scans, separately long common prefixes and short
keys. No default change without controlled serving and signed exactness.
Committed deep-prefix result: direct comparator point hit 5.36 -> 1.38us,
miss 5.17 -> 1.19us, all 3/3 beats both flanks and same allocations.
Short hit 434 -> 373ns (3/3); short miss 270 -> 251ns (2/3);
128-row deep continuation 149.8 -> 76.7us (2 wins / one noisy loss).
Short continuation 33.31 -> 33.77us with 0 wins / two flank losses (~1.4%
median) requires an independent mixed and short-only confirmation. The
first-byte guard was slower on long hits/scans and did not clearly improve
the short controls. Retain direct Go comparison as the simplest working
candidate, not production until after focused and signed paired proof.

Next grouped Object LIST hypothesis: do not first change the eight-fold
seek threshold, since an earlier seek also changes which persisted
pages are examined before returning. Instead price making the existing
forward seek cheaper without changing its destination. nsTableIter
already owns a validated page; if table first-key directory boundaries
prove the target is in that exact loaded page, reuse the existing page
and key scratch, but derive restart offset and rebuild as iter() does.
If the base has a pending error, keep the existing defensive guard.
For an overlay already positioned at or beyond a strictly forward target,
a re-seek is redundant; prove this under repeated grouped seeks, empty/
frozen overlays and concurrent mutations before changing it. Instrument
actual base pages read and seek allocations on fanout 4/12/32/256/1024,
both cached and freshly reopened, with exact signed tokens. No new
persistent index, skip policy, or assumption that part-index CRC tests
transfer across this path.
group-seek-arm.py prepares two independent prototypes atop the new
pending-error guard: (a) factor the same restart-positioning logic and
re-use a still-valid current verified page only when exact directory
boundaries select it, and (b) avoid restarting a forward overlay iterator
already beyond the target or exhausted. Both need exact tests across
frozen/current overlays, page transitions, multi-byte delimiters, and
clone/reopen. Neither changes the existing eight-member skip policy.

Short-range iterator literature: [RIOKV (2025)](https://link.springer.com/article/10.1007/s11227-024-06735-0)
has a publisher abstract but subscription full text. It motivates
measuring unnecessary iterator construction in very short scans; the
engine topology and paper performance figures do not transfer. In
ZeroS3, newNSView currently allocates an overlay iterator even for an
empty layer. Skipping only len(blocks)==0 is a separable control; testing
already-exhausted positioned layers additionally requires proof that
every use of the resulting view only seeks forward. Price it against
warm materialized empty/small pages, current mutable rows, and frozen
overlays separately; leave snapshot epoch behavior alone in that arm.
The recent OR-LSM DOI 10.1145/3848516 was noted but the primary ACM text
did not load in search; no design or result claim from it was carried.
Verified empty-layer reasoning in current code: v.from is only used as
base (-1) versus some overlay (>=0); relative order among nonempty layers
still determines precedence. Skipping a truly empty layer before allocating
nsOvIter therefore preserves that ordering. Separate hypothesis: store
nonempty nsOvIter values contiguously in the view instead of a slice of
individually allocated pointers; make it lazy for zero layers. Max layers
in current callers is two, but preserve generic behavior rather than
hard-coding a two-layer correctness cap. Compare empty/no-overlay, one
mutable overlay, and frozen+mutable paired; prove tombstone and shadowed
row ordering on real committed LIST/history. Embedding/reinitializing the
base iterator is another experiment, kept independent of same-page seek.

Two SIGMOD 2026 full primary papers available from the authors:
- [Group Caching](https://people.iiis.tsinghua.edu.cn/~huanchen/publications/group-caching-sigmod26.pdf)
  exploits the cost difference between caching a whole block and only
  its minimum scan-visible group, and considers cache-space competition
  under point-heavy mixtures. ZeroS3's namespace layers do not match
  the many RocksDB levels. A future experiment should use a fixed byte
  budget and report both hot point hits and repeated group scans with a
  generation rollover, not transplant their reported ratios.
- [Aeris](https://people.iiis.tsinghua.edu.cn/~huanchen/publications/aeris-filter-sigmod26.pdf)
  separates spatial and temporal skew of empty range queries. Before a
  new filter, quantify repeated empty prefixes against exact scan cost;
  a verified generation-bound absence hint cannot authorize skipping
  new overlay rows or observed errors. Existing first-key directory
  boundaries alone cannot prove an interior miss without an authenticated
  last-key or actual row check.
Group seek stage: all three variants signed hashes exact (10 pages each).
Fixed 8-row skip policy, real 4/12/32/256/1024 folder widths and replayed
overlay. Page reuse cut 12-wide warm 64-folder allocation 16.5KB -> 5.9KB
but 77.9us -> 78.4us; 32-wide 16.4KB -> 6.7KB and 88.3 -> 78.1us,
while 256-wide wide page 29.0 -> 32.4us with no alloc savings. Overlay-
only timing mixed and allocation unchanged. No default on these arms.
"Fresh process" cache counter was zero in all cases after OpenStore;
no claims about cold disk reads. A second page prototype can avoid the
lower-boundary check: if current validated base key is already at or
above the forward goal, reuse that cursor outright. Otherwise the
target is after the current page's first key, so just its next-first-key
boundary decides same-page reuse. Preserve pending errors and confirm
all signed outputs and cross-page controls before adoption.
Additional reset-only alternative in group-seek-reset.py: keep only the
base iterator's owned key scratch and rebuild its fields in place for a
forward seek. Unlike same-page reuse, it still invokes the same page
lookup/CRC and restart code, so cache admission/touches and the existing
selection threshold don't change. Compare against stock and same-page/
already-ahead independently; the parent nsView owns its row key, and
discarding the earlier payload is allowed only after its result has been
consumed. Keep the pending-error guard upfront. No memory allocation
claim until benchmark.

Next non-LIST candidate: findHistoryVersion (restore and replica HEAD)
currently materializes the entire persisted version list under s.mu
to return one row, even on a miss. Warm mutable/frozen history rows
already exist as immutable entries, so keep their lookup path. For
confirmed persisted rows, first isolate a shared single-row decoder
with identical UTC/legacy time, dictionary/identity, sequence and tail
validation; a point consumer can reuse one row buffer and retain only
the first matching ID. Do not return early before validating the rest
of that persisted row: incumbent checks the complete payload. Preserve
bucket checks and ns.fail behavior and do not add a second divergent
decoder. Price full decode versus shared selective materialization on
real reopened histories (minor/sparse/wide version counts, first/mid/end
hit, miss, concurrent normal replica/restore). If savings are mainly from
UUID formatting, independently test stack-based ID comparison with
canonical string equality and legacy form; no new format or index.
CLI ListVersions moves sort only if rows are demonstrably unsorted; its
separate process doesn't contend with a server's s.mu, so not a priority
for writer-tail claims.
