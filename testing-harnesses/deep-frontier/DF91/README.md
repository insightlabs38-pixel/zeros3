# DF91 — authority record storage and physical metadata frontier

Pin research/next 690e79c4 (DF89_COMPLETE DF90_COMPLETE DF89_DF90_INTEGRATED). Investigated by the first owner,
recovered by the DF92 integrator, finished (grouped default, test adaptation, DF88 seam) by a third owner; see STATE.md.
Lab: code/zeros3_df91lab_test.go.txt (tag df91lab), N distinct one-chunk objects given pin records through the
production authPublish path; footprint by st_blocks, publication, reopen, 20k hit + 20k negative lookups with an
exact inventory oracle (authFiles vs the lab's live set), churn by authRetireMany, agCompact, deep verify
(DF91_GROUPS=1 grouped, unset loose: the lab sets the layout itself). Literature: LITERATURE_NOTES.md (LFS
cost-benefit cleaning, WiscKey GC ordering, SILT index tiers, restic prune, perf-book measurement notes).

**Cost map (raw/n50k.g*.txt, 50k pin records of ~89 B).**
| | loose (legacy record files) | grouped (recgroup) |
|---|---|---|
| allocated per record | 4249 B (50,000 files, 257 dirs) | 133 B (5 files) |
| publish p50 / p99 | 273 / 698 us (file+fsync+rename+dir fsync) | 96 / 259 us (append+fsync) |
| warm hit p50 / p99 | 8.8 / 25.6 us | 1.4 / 3.1 us |
| negative lookup p50 | 6.7 us | 3.0 us (legacy-file probe + second refresh) |
| deep verify | 2.07 s | 1.44 s |
Every GET in a store holding any record calls authLoad, so the negative path is on the ordinary read path.
Compaction after 20% uniform churn moved 0.56 byte per byte reclaimed. The same ordering held at 2k records.

**Decision: grouped records are the native publication default** (zeros3.go 16e4, `agWanted`). Contract, checked
in source and by tests:
- The first grouped publication raises `recgroup` before its frame exists: authWriteGrouped calls ensureFeature
  (FORMAT.json written durably, root fsynced) before agAppendHooks. TestDF91GroupedDefault reads the on-disk
  FORMAT.json at every `ag-frame-written` hook.
- A reader without the feature fails closed: loadOrInitFormat refuses an unknown feature by name before anything
  else is read. TestB9OldBinaryRefuses: the B8 build's stats/verify/gc/repack refuse naming `recgroup`, store untouched.
- Legacy record files keep reading (a content the log never names falls back to its file); no migration. Under
  the default alone, maintenance leaves a legacy-only store's files and format floor as they are: repack now
  regroups only a store that already has `recgroup`, or on explicit request (ZEROS3_RECORD_GROUPS=1,
  -record-groups, `authority groups -enable`). That is what repack did to such a store before DF91. The floor
  is raised only by a publication or an explicit request. Once the store has the feature, repack moves the
  remaining files into groups (B9).
- ZEROS3_RECORD_GROUPS=0 keeps publishing record files while the store has no `recgroup`. `authority revert -all`
  and `authority groups -disable` lower the floor as before (unchanged). A grouping build raises `recgroup` again
  at its next publication unless =0.
- Bounded, unchanged B9 behavior that the default makes visible: a damaged frame is never rewritten implicitly.
  After the content is repaired or recovered, deep verify keeps naming that group region until the groups are
  rebuilt (`-disable`, then `-enable`; test helper verifyRepaired). A legacy file is simply replaced. A damaged
  frame at the very end of an unsealed group cannot be told apart from a torn append, and the next appender cuts it.
  Every case fails closed.

**Defect repaired (exposed by the default).** maintDropBrokenRevived (online maintenance, DF39) held `pubMu` and
retired a grouped revived record through authRetireMany, which locks `pubMu` again: a self-deadlock reachable only
in the grouped layout (the legacy branch unlinks the file). It now calls authRetireManyLocked.
TestDF39OrphanBodyReusedDuringPass/maint-swapped hung on the first frozen candidate (a76bc21b, validate.sh fast
timeout, raw/final-validate-fast-a76bc21b.txt); it passes in both layouts, under the retire-all lane and -race.

**The 11 legacy-pinned tests** (B10-0 pinned them with authLegacyLayout). Behavioral tests now run as subtests
`grouped` (native default) and `legacy` (one-file fixture) through authEachLayout. The mutations act on whichever
layout holds the record: authDropRecord (unlink / tomb frame), authSetRecord (rewrite / superseding frame) and
authGarbleRecord (junk file / flipped frame byte with a frame after it). All are in zeros3_b10_test.go.
| test | asserts | disposition |
|---|---|---|
| TestAuthorityGCFailsClosedOnMissingBase | a dropped pin base fails reachability and gc closed | behavioral, both layouts |
| TestAuthorityObjectRepairPreservesRecordUntilExactReplacement | a failed repair write leaves the damaged record exactly in place; the retry repairs; exact + verify | behavioral, both |
| TestAuthorityRecoverPeerClosure | peer recovery of a dropped base and a damaged root; a failed write keeps the previous root; wrong revision, unknown version and offline peer refused | behavioral, both |
| TestAuthorityRecoverPeerWithExactCDCFallback | a damaged delta record is recovered through export or exact CDC fallback | behavioral, both (inner subtest renamed legacy-peer=) |
| TestAuthorityCopyAndRestoreOfBodyOnlyContent | copy and restore of body-only content; a broken closure refuses the copy invisibly | behavioral, both |
| TestAuthorityNestedRangeExecution | nested windowed ranges exact; damaged piece and missing parent never serve wrong bytes | behavioral, both (x zw1/zw2/zw3) |
| TestAuthorityPartialReadBinding | forged records (substituted envelope or base, inconsistent segment directory) fail closed | behavioral, both |
| TestB8RecordShape | rep shape refusals; a removed stream record fails reads and deep verify; restored exact | behavioral, both |
| TestB10SpliceDamage | a missing, then damaged, deep stream record: reads fail closed, deep verify and gc refuse; restored exact | behavioral, both |
| TestAuthorityStreamAndIQ3FeaturesRefuseOlderBuilds | an older build refuses naming exactly the tested feature, store untouched; revert -all clears it | compatibility: legacy fixture where the older build predates recgroup (4 cases); the zw3 case (older build DF29 reads groups) runs grouped and asserts recgroup |
| TestB9MixedLegacyAndGrouped | record files from before grouping read beside groups; a grouped generation supersedes its file; repack regroups | physical/legacy compatibility: explicit legacy fixture kept |
The default also affected TestFB12WindowedDryAllocationMatchesPublication (record priced as a group entry: both
layouts) and TestDF87BodiesEqualIncumbent/base-record (tomb; plus a base-record-file legacy variant). TestDF40Compat
(marker-free store) still requires no feature at all, except `recgroup` when the retire-everything lane's hook
published records (layout, not journal shape). runHelper
children now inherit the parent's pinned layout. TestDF91GroupedDefault covers the default directly: publication,
reopen, lookup, negative lookup, gc/repack/compaction, verify, and the legacy-store path.

**Retained: packed resident index.** agLog.win holds 16-byte agSlot values (seq/off/len as uint32 plus kind),
with an exact wide-location fallback map. A/B at 100k grouped records (raw/idx.*): -2.1 MB heap (~21 B/record, ~28%
of the index), reopen and lookups unchanged within noise. The ~470 B/record heap growth in the lab is mostly the
100k objects' namespace state, not the authority index. Two B10 stale-locator tests call x.put instead of
assigning x.win (same state, same assertions).

**Negative lookup.** A miss costs only the freshness checks: loose stat(log dir)+open(ENOENT), ~4-7 us; grouped
fstat(last group)+open(legacy ENOENT)+fstat, ~3 us. Each check is what makes visible a record that another process
published, or moved into the log, between steps. Removing one needs a cross-process generation the store does
not have (IDEAS.md). Kept. The grouped default removes the per-content open from the GET miss path.

**Left unchanged (no consequential cost measured).** The first owner planned publication batching across
optimizer applies, LFS cost-benefit compaction in place of the fixed 0.75 live threshold, and optimizer roundMeta
pricing. None showed a measured cost at the lab counts: grouped publication is one append+fsync, 96 us p50;
compaction moved 0.56 B per reclaimed byte at 20% churn, and it applies to grouped stores only. The grouped default
exposed no defect in them. None was tuned blind.

**DF88 fast-lane failure (not DF91).** TestDF88BodyProofsWithinBudget/base-chunk asserted overlap of body proofs
that the scheduler could serialize (fails on the pin under GOMAXPROCS=1; raw/df88-budget-gomaxprocs1.txt). The
byteGate gained a nil-by-default `admitted` callback, set only through verifyBodyGateHook. The test arms a one-shot
rendezvous for the 64 MiB / 8-worker case only: the first admitted proof holds its bytes until a second is
admitted. Preconditions: at least two bodies, none windowed, two fit the gate. No sleeps. The budget, overlap and
incumbent assertions are unchanged.

**DF23 authority-lane failure (not DF91).** TestDF23DiskCacheRestart failed the retire-all lane once on the second
candidate ("warm restart fetched remotely: Gets:1"), as on DF86, in both layouts (4/160 grouped, 3/160 legacy under
load). Cold-pass stats from 13 captured failures rule out a lost write: every page the cold pass fetched came back
from disk. The warm pass's sequential readahead, sized from the measured link and from which reads hit, ran 50-55
pages past anything the cold pass touched and fetched them in one speculative GET. Production behaviour is right.
The warm pass now reads with readahead off; the cold pass keeps it, so its read-ahead pages must still come from
disk. Assertions unchanged; 400/400 under the same load (raw/df23-readahead.txt).

**Qualification (final frozen tree, see STATE and raw/).** Focused tests: raw/final-focused.txt. DF88 focused,
GOMAXPROCS=1 and default: raw/final-df88.txt. Targeted race: raw/final-race.txt. Lanes: raw/final-validate-*.txt
(first candidate: fast failed on the deadlock above; second: fast PASS, authority failed on DF23; final tree: the
second plus the DF23 test fix 6d79c801, authority PASS: retire-all 2191 pass/282 skip/0 fail, native
109 pass/11 skip/0 fail). Result: DF91_COMPLETE, grouped records the native default.
