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
