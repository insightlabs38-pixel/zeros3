# F33: backup, recovery and resilience architecture

**Verdict.** The DF38 managed backup is correct, but every generation pays for the whole store three times. It makes a full copy of the store, does a full GET of every remote object, and restore re-hashes the image twice. A research patch (patches/f33-recovery.patch, off by default) removes most of that cost without weakening any check. It adds:
- base-linked incremental capture;
- proof reuse with a stated freshness contract;
- batched fsync;
- a single artifact check in restore.

All 36 scored chains pass the correctness gate, including 18 on a held-out family. Two findings set the long-term direction:
1. A managed backup is not a second fault domain. It keeps the only remote copy safe from ZeroS3's own collection, not from losing the bucket. Only bundles and peer replication survive that.
2. Remote collect deleted 0 objects in every chain, because the offloaded packs stay partly live.

Pinned to research/next 9bbd2c9ef (DF91_COMPLETE), Go 1.27.5. Rules were frozen in FROZEN.md (44ad134de) before any scored run.

## Ranked architecture
Immediate changes (measured, with tests):
1. **M1 incremental capture plus proof reuse** (`-base`, `-proof`, `-proof-age`).
   - A file is hard-linked from the base generation only when H(source) == H(base file) == the base inventory line. Otherwise it is copied and counted.
   - A remote object skips the GET only when PROOF.json (sealed, bound to the backup id and manifest) proves it within the proof age, and a LIST shows it present with the same size, last modified more than 5 s before the proof.
2. **Single artifact check in restore.** This changes the default path, so the A/A arm is not inert. Reader restore cpu fell from 0.59 s to 0.50 s.
3. **M2 batched durability** (`-sync-workers N`). Files are fsynced in groups of 256 by N workers, and the first error fails the run. The frozen rule picks a default of 4 workers.

Long-term options (IDEAS.md, not built):
- rolling or sampled proof refresh (Pastiche);
- remote pack cleaning with a liveness threshold (Cumulus);
- resumable restore (OpenZFS receive token);
- a second, independent domain through scheduled bundles or replication;
- selective replication of high-fanout packs.

## Contracts
- **Proof freshness.** An inherited object was read in full at most `-proof-age` ago (7 days by default for create; 24 h in the matrix). Since then it has been seen by LIST with the same size and an older last-modified time. Bit rot inside the proof age is found only by a full verify (`-proof-age 0`, the default for verify and restore) or by scrub. The 5 s skew assumes the backend's clock and ours agree within 5 s.
- **Linked generations share inodes.** Damage to a linked file hits every generation that links it. Tests show verify catches it in each one. Artifacts must never be written in place.
- **Fencing is unchanged.** Registry, owner fence and protected roots are DF38's and are not claimed here.
- **Base refusal.** A base from another repository, with a tampered or truncated inventory, missing, released, or equal to dest is refused before anything is written.

## Measured results (scored, median of 3 rotated rounds, s or MB; inc = pin, new = patch)
| family / shape | step | inc | new |
|---|---|---|---|
| dsrc TIER=1 | B1 quiet backup: wall, writes, GET | 1.68 s, 9.29, 31.38 | 0.28 s, 0.14, 0 |
| dsrc TIER=1 | B3 after edits: wall, GET | 2.71 s, 52.63 | 1.84 s, 21.25 |
| dsrc TIER=1 | four generations on disk | 70.15 | 35.34 (50 %) |
| dsrc TIER=1 | reader restore R3R | 2.53 s | 1.57 s (proof) |
| dsrc TIER=0 | reader restore R3R | 6.65 [6.44..7.28] | 3.71 [3.57..3.72] |
| hpy held out TIER=1 | B1 / R3R / artifacts | 1.18 s / 1.28 s / 5.50 | 0.17 s / 0.90 s / 3.07 |
| hpy held out TIER=0 | R3R | 1.91 [1.91..2.06] | 0.67 [0.64..0.68] |

Other results:
- Time to first read through serve (T3R) was 0.05 to 0.16 s in every arm and family.
- Full remote verify (V3) is unchanged at about 2.3 s. Proof verify (V3P) on dsrc is 1.43 s (TIER=1) and 0.90 s (TIER=0).
- RPO is the backup interval. A quiet incremental generation costs 0.17 to 0.28 s and almost no I/O, so much shorter intervals become affordable.
- RTO is about R3R plus the local data rate.
- Hypotheses H1 to H6 hold on both families: raw/score-*.txt, raw/sweep.txt.

Dev comparators (pin, dsrc TIER=1, unscored):
- Full bundle B0: 9.90 s, 36.8 MB file, deltas up to 27.3 MB. Restoring the whole chain took 6.74 s and wrote 475 MB.
- Replication B0: 11.06 s pushing 116.8 MB, then 1.15 s when quiet.
- Both cost more than managed backup, and both are the only fixtures that survive losing the bucket.

## Repair economics (post-freeze fixture: code/repair.py, raw/repair-*.json)
Four local stores were restored from scored chains, with 4 to 7 real packs each. Every reconstruction was accepted only when the SHA-256 of its body equals the pack id and the whole-file hash matches.
- **S1, per-pack XOR sidecars (existing `pack-parity`), 18 to 21 % overhead.** Repairs 1 flipped 4 KiB sector 40/40 times. With 2 sectors it repairs 29/40, and with 4 sectors 16/40. It never recovers a whole lost pack (0/21).
- **S2, cross-pack XOR over one group.** Recovers every lost pack (21/21). Overhead is 27 to 94 % because the parity is padded to the largest pack, and each repair reads the whole group (25 to 76 MB).
- **S3, replicating the highest-fanout packs within S1's byte budget.**
  - On dsrc it covers 1 to 2 of 5 to 7 packs (31 to 55 % of the subjects at risk).
  - On hpy, 3 small packs (under 1 MB, about 4 to 6 % overhead) carry 73 to 81 % of the subjects at risk. Blast radius is not proportional to pack size.
- Takeaway: XOR at the scale of these stores is a poor buy for whole-pack loss. Choosing what to replicate by fanout looks better, but this is a small fixture. It is a cost model, not a production claim.

## Staged path
1. Land the single artifact check in restore, plus `-sync-workers 4` with its error path.
2. Land `-base`, `-proof` and `-proof-age` behind the flags, with the contract above in the docs.
3. Add rolling proof refresh, so the proof age stays bounded without a full GET.
4. Add a second domain: scheduled bundles or replication, sized by fanout.
5. Add remote pack cleaning, then resumable restore.

## Disclosures and what is untested
- **Crash testing.** Crash points are process kills at 7 hooks, not power loss, and there was no block-level record and replay.
- **Lanes not run.** The fast, authority, g1 and root-qualify lanes were not run (research-only patch). 75 focused DF38/DF22/F33/backup/bundle tests pass (raw/reg-patch.txt).
- **Timeline.** It is compressed. B3's new packs were offloaded less than 5 s before the proof, so they were re-read by design. Real gaps would inherit them.
- **Sweep default.** The sweep picked 4 workers, but the matrix ran with 8. The two medians differ by 0.4 %.
- **Invalid and stray runs.** Dev runs dev-inc-1 and dev-new-1 are invalid (a stale backend). A stray idle server ran for about 2 minutes during two scored dsrc runs, which were kept (raw/run-notes.txt).
- **Repair fixture.** It ran after the freeze. Its first run used the wrong pack identity (a whole-file hash) and rejected everything. It was fixed and rerun, and the first run is kept in raw/repair-run1.json.
- **Coverage gaps.** There was no dbin family. Plank FAST'12 and SD codes were read at abstract level only. All backends are local simulated endpoints. Bundles and replication were measured only as dev comparators.
