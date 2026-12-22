# DF126: lost replies and maintenance backlogs
Baseline research/next acf2bf82 (DF125_COMPLETE, engine blob ced17be5). Contributor slot 1; DF127 integrates, qualifies
and publishes. No wire, format, encoding or server request change.

## Defects (1-6 fail on the baseline engine in zeros3_df126_test.go: raw/baseline-repro.txt; 7 and 8 by reading)
A request the peer applied and whose reply was lost (reset, or a 502/503/504 from a proxy) ended in one of five ways:
1. **Lost update.** The native replication window (default of `replicate -recursive`) re-replicated every object with a
   *refreshed* precondition: a duplicate version each, and a newer object of another writer silently overwritten.
2. A namespace batch answered 500/502/504 counted as "nothing ran": every entry ran again on its own (duplicates).
3. A batch cancelled before its first entry left an all-skipped reply; replaying it failed up to 128 entries.
4. Restore's witnessed commits, and any v1 commit behind a gateway status, were reported failed though applied.
5. A single authority import failed its object although the destination answers a repeated import idempotently.

Online maintenance did not converge in three cases:
6. **A mixed store kept its text raw.** Loose files that fill their blocks were priced as one group, so in a restored
   store with most bytes in media nothing (or by sampling luck everything, media included) was packed, for good.
7. One pass packs at most 512 MiB of loose files and deletes at most MaxDeletes (262144) dead ones, and neither rest
   counted as a backlog: with the default 1 h interval a large restored store drained 512 MiB an hour.
8. A failed plan-cache merge forgot the size of the segments it kept (disposable accounting only).

## Changes (zeros3.go)
- `settleLostCommits` is the one way a commit window (directory sync and replication) settles: one describe finds what the
  destination already holds as committed; the rest commit once more under the precondition the window *first* saw.
  `reconcileSyncCommit` also takes witnessed commits and 502/503/504. `nsBatchClient.send` asks again under its token
  after 500/502/504; an all-skipped reply is resent, bounded. `authPrepared.commit` retries. RFC 9110 9.2.2 allows
  exactly this: repeat a non-idempotent request only after checking the target's revision or knowing it is idempotent.
- `looseCompressible`: files whose slack alone does not pay are offered only if they compress. 64 files in digest order
  (a random sample; two 4 KiB reads each) decide whether the rest are probed; results are remembered per process.
- `MaintReport`: `loose_deferred`, `loose_probed`, `dead_deferred`; `continuation()` and `foundNothing()` use them.
- docs: "Client retries" (protocol), loose packing and the import format rule (operations).

## Results (bytes are deterministic; files aged equally in both arms; raw/loose-mix.txt, code/imp.sh)
| imported + restored store, `-maintenance all` | start | baseline | candidate |
|---|---|---|---|
| dev: 20 MB source text, 60 MB random | 89 MB | 86 | 73 |
| dev: 10 MB text, 60 MB random | 78 | 77 | 71 |
| held-out (picked before the run): docs, icon zips, an app zip | 32 | 24, 19.6 MB rewritten | 24, 5.0 MB rewritten |
| control: 60 MB source text | 65 | 18 | 18 |

Commands: `mktree.py OUT MB FILE_KB` (text; media are `random.randbytes`), `code/mkbundle.sh TREE PORT`, then
`AGE=1 BUN=<name> code/imp.sh BINARY NAME PORT 25 2s`. code/*_test.go.txt are copied to the root to run.

Baseline outcomes on a mix are luck: over 10 runs of 1500 loose files of which 375 compress, it packed all 1500 four
times and none six times; the candidate packed the 375 in 5 of 5 (raw/passcost.txt, base/new/base interleaved). A pass
over media only costs the same only within noise: 5 candidate runs, passes of about 27 to 53 ms in either arm, medians
34.3 ms against 36.6 and 34.5. The files had just been written, so the page cache was probably warm: the cost of the
probe's reads with a cold cache was not measured.

## Checked and not changed
- Plan-cache drafts are kept once a history passes nine version directories (the sibling window slides). Measured over 30
  versions: 22% of 2.1 MB is garbage, disposable, and gone at the next whole pass (raw/plancache-history.txt). Compromise.
- A bundle import that nothing writes to stays at format 1 and loose (62 MB; 14 after `compact`). DF90/DF101's
  no-format-raise rule is kept and now documented; packed import is DF130.
- A server restart between a batch and its retry still reports "outcome unknown" (DF121's tested contract). A single v1
  commit is still never resent (DF124). DF125's F45 patch 01 work (materialized chunks in packs) holds in both modes.
- Found by the real-store run, not the tests: my first probe crashed a pass without a duty limit (nil checkpoint). Fixed;
  the tests now cross that path.

## Effect on earlier claims
None of DF125's benchmark numbers is invalidated: its lanes lost no replies, its restore cell packed (446 to 208 MB) with
2 s passes. Defects 1-5 affect versions and outcomes of client runs under faults (1 can lose a concurrent write); 6 and
7 affect allocated space only; 8 only disposable state. Stored bytes were always exact.

## Tests (focused; raw/suites.txt). No fast, authority or other blanket gate was run
- zeros3_df126_test.go (9 tests) and five rows in TestDF37ContinuationRule. The client tests fail on the baseline; so does
  the mixed-store one. The backlog tests need the new report fields.
- Client set (DF124's `-run` list plus DF86/88/89/99/100/121/124/126): 576 pass, 0 fail normal; retire-all 570 pass, 5
  fail. Those five are TestAuthority* tests the gate runs natively; the same five fail on the baseline engine in
  that mode and pass natively here.
- Maintenance and plan-cache set (DF24/27/28/37/41/45/48/54/72/79/85/92/101/105/116/118/125, Maint, FB): 306 pass, 0
  fail in each mode. Race on DF126/121/124/101 and the DF37 runner: clean.
- Regenerated: rgProducerSums/rgProducerSource and the zeros3.go section index. Test selectors and costs were not touched.

## Handoff to DF127
- Merge conflicts to expect: `maintPackLoose`, `continuation`, `foundNothing`; the client commit paths; the source map and
  producer sums must be regenerated once on the combined tree (ZEROS3_PRODUCER_UPDATE=1, TestDF45ProducerIdentity).
- Whole reads: untouched. `looseProbe` reads unverified bytes, only to choose candidates; the pack writer still verifies.
- Behaviour to know: loose media files now stay loose in a mixed store where a lucky pass used to pack them too.

## Limits
The mixes are synthetic apart from the held-out one (32 MB, one file system). A mix with under about 3% compressible files
is found over several passes, 64 files at a time, and only while passes run. The class of a file is forgotten at a
restart and probed again. The perf-book repository (dendibakh/perf-book) was reachable: this work asked for it under
a wrong owner name, took the refusal for lack of access, and read only its author's article on comparing measurements.
Sizes here are byte counts, so little rests on timing.
