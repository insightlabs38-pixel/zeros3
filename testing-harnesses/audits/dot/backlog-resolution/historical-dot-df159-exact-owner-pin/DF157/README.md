# DF157: a serving store repairs its damaged packs

Baseline research/next 16ab8f1f (DF152-DF155, engine 3a9ca639). Engine here: 7d226281, section 16k. Host: 4 vCPU, one ext4 disk, Go 1.27.5; load generator and
server share it. **Outcome: `serve` replaces a damaged sealed pack with the same bytes while it serves, and reads it from its protection set until then. On by default; no
format, feature or flag is new.** Same host, one process: this is not high availability.

## The repair unit
One sealed local pack, (tier, id). The id fixes every byte, so the repaired file is the same file: locators, generations and pins stay true. Retirement drains readers and
holds the reader lease because it takes bytes away; a rename of equal bytes takes none, so neither is needed (DF141's IDEAS expected the lease). Before, `protect repair` and scrub
repair needed the server stopped; `zeros3 repair -from` already ran beside it, but only adds loose copies.

## What was built
1. **Reads while damaged** (`healRead`): when every copy of a record fails, its bytes are decoded from proven slices of the set, then decoded and hashed as usual. Requests only:
   verification, marks and carries still see the damage, and a pass over an unreadable manifest still deletes nothing.
2. **Repair** (`healer`): one worker, one pack, half of a processor. Sources: the set; other copies in the store (raw and independently coded records). A sound pack is never replaced.
3. **Publication** (`healPublish`) under `retire.mu`: a pack retired while its repair was staged stays gone.
4. **Writers** (`casStatPut`): the pin acknowledged a PUT by deduplicating against a pack that was damaged or lost. Once damage without a source is known, the content is stored again,
   reads work at once, and the pack is restored from the new copy.
5. **Packs absent at open** (lost file, damaged index) are rebuilt from sets when the server starts.
6. **Check**: every pack and set once in 21 days (HDFS's default), within a day after damage was found, since latent errors cluster (Bairavasundaram 2007). Only with sets.
7. `GET/POST /_zeros3/v1/repair`. `clean` = all damage found is repaired; `all_checked_since` = every pack was read. Queued, unavailable, deferred and recovered bytes are separate.
8. The staged file is proven by its id instead of decoding every record, offline too: the id is a digest of the body. Four packs (19 MB): 788 to 257-382 ms.

## Held-out results (python 3.11-3.13 trees, 187 MB in 946 objects; 600 requests/s, 2 interleaved rounds; raw/held.jsonl)
64 KiB overwritten in each of 4 packs (local sets) or 4 pack files deleted (4+2 domains, directories of one disk). 2400 requests from the damage on.
| | requests failed | until restored, ms | repair, ms | read / written |
|---|---|---|---|---|
| online, local | 0, 0 | 284, 414 | 162, 353 | 2.0, 2.8 / 11.0, 18.3 MB for 0.3 MB recovered |
| online, domains | 0, 0 | 1671, 1913 (*) | 183, 128 | 7.6, 4.3 / 7.6, 4.3 MB |
| pin: stop, `protect repair`, start | 430, 535; 410, 391 | 717, 895; 687, 653 | 683, 863; 649, 617 (with its deep verify) | |
| pin: stop, copy the packs back, start | 37, 46; 36, 34 | 62, 79; 61, 60 | 20-44, no proof | needs a full copy |
(*) No read touched one or three of the packs; the lab asked for a check after 1.5 s. Left alone, such a pack waits for the check, up to a day.
- Every run ended with the original pack bytes, a clean deep verify, every object and every acknowledged write exact.
- GET p99, ms: idle 35, 42, 36, 30; online 32, 42, 43, 45; runs with a full check 40, 69, 38, 35 (within the 0.2-0.3 s of
  the check itself 31, 28, 35, 40; the run at 69 was slow throughout). The A/A spread is as large as any effect, so small ones are not excluded.
  Server CPU -2 to +9%, peak RSS inside the A/A spread.
- One record, one core (raw/reads.jsonl): 0.20 ms healthy, 0.42 ms from a local set with two columns lost, 0.28 from domains; p99 1.7, 3.8, 1.9. Development set: p99 1.4 against 10.1.

## Negatives and limits
- Restoring from a full copy is the shortest outage (60-80 ms) if one exists beside the store, at 100% space against 39% here.
- Until damage is noticed, a write can still be deduplicated against it. A pack lost whole without a set cannot come back; new writes and `repair -from` serve its content.
- Without a set, packs whose damaged records are coded against others (reference, relative, dictionary) are not restored; a dead record without another copy blocks its pack too.
- Not covered: journal, snapshots, manifest files, loose chunks, authority logs, active segment, remote bodies (DF156 has metadata). Local sets do not bring back a lost large pack.
- Check state is lost at a restart. A set's missing file is left to maintenance. Crash tests are in-process panics, not power loss. No disk-bound store was measured.
- No "Atlas" document is in any branch; F47, F48, DF119, DF120, DF141-143 and the source were used.

## For DF159
- Interfaces: `Store.startHealing/stopHealing` (serve, Close), `healNote`, `healRead`, `healSuspect`, `healPublish`; maintenance waits for `healer.exclude` instead of returning
  `errMaintBusy`. A new immutable unit (DF156, DF158) can use the same rule if its name fixes its bytes.
- A path that replaces or unlinks a sealed pack must hold `retire.mu`, or `maintMu` for cold packs. A change of pack identity needs TestDF157RecordForms and TestDF141CurrentPacks.
- Shared code touched: `casReadH`, writer presence checks (loose, segment, pack and volume sinks), `repairScrubPack` and `protRepairPack` (a publish argument), `maintProtect` (its pace is `pacer`),
  the quarantine. Taken: section 16k, `/_zeros3/v1/repair`, staging prefix `protect-`, report field `rebuilt_bytes`.
- To regenerate on the combined tree: source map, `rgProducerSource`/`rgProducerSums` (TestDF45 producer tests fail until then; not run here). Costs of the 10 new tests: raw/tests.txt, 0.1-2.4 s.
- Tests: raw/tests.txt, all pass: normal 53, retire-all 14, race 13 without a race; 108 s summed over the lanes.
