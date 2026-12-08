# DF56 · Unified durable publication

**Verdict: DF56_PARTIAL.** DF56 adds publication units, a new native publication path with its own format fence (section 4e of zeros3.go). One segment write and one fsync now publish an object-root commit group. That group is the chunk and manifest records of every member, followed by an authenticated copy of the exact journal frames the group appends. The journal is written after the unit and fsynced only before a seal. An owner open puts back, byte for byte, any frames the journal lost.
On authentic small files this writer cuts device bytes per PUT by 21–40%, halves device writes and lowers p50 latency by 18–26%. It passed the kill, redo, mutation, compatibility and remote lanes.
It ships **opt-in** (`ZEROS3_PUBLICATION=txn`), for two reasons:
- frozen rules failed in both confirmations (below);
- the fence stops DF55 builds from opening the store, and there is no downgrade command yet.

Source: DF55 close `32b1e8b7` (engine 7d13ee64). The earlier DF56 claim had expired unrenewed and was reclaimed (LEDGER). The final engine is `zeros3.go` fa4a44c3.

## Design (zeros3.go 4e; [LEDGER](LEDGER.md) holds every decision)
- **Live cost (DF55, F22 barrier map).** A 1 KiB PUT paid two barriers: the segment fsync for the chunk and manifest, then the journal fsync for the frame. Both files grew, so each fsync was also an ext4 metadata commit. On this host that came to about 20 KB of device writes per PUT. Fsync issues no device FLUSH here, so flush counts cannot be measured.
- **Unit.** A raw pack record named by its SHA-256 and holding: the frames' bytes, their offset and first sequence, the 32 journal bytes before them, and an HMAC-SHA256 under `journal/txn.key`. That key is never exported, so uploaded content can never pass for a unit. The unit is written after the records it publishes. Segment recovery keeps only the longest re-hashed prefix, so a durable unit implies durable records.
- **Order.** Unit durable → frames written to visibility.log → watermark → acknowledgement. The kill lane found the first ordering (frames written before the unit) unsound: a kill left frames whose records did not exist. A seal waits until every unit in the segment has its frames written, then fsyncs the journal; only after that does a unit become a dead pack record. If the frame write fails, the segment is kept for redo.
- **Redo (owner open, before the journal is validated).** Every unit of the open segments is compared with the logical journal, sealed history included. From the first missing unit, the units must form one contiguous chain, and its predecessor bytes must match. Redo quarantines the replaced bytes, writes the chain and fsyncs it. Any other state refuses the open and leaves the journal unchanged.
- **Compatibility.**
  - The key is made durable, then FORMAT.json gains `txnpub`, before the first unit is written. DF55 (`09168c9f`) refuses such a store in both verify and serve.
  - The split writer still redoes and seal-syncs a txnpub store.
  - Journal, pack and segment bytes are unchanged, so sealed packs, J1/J2, backups and replication are unchanged. A unit is just an unreferenced chunk to every pack reader.
- **Faults.**
  - An out-of-space segment write is durably cut back and reported transient.
  - A failed segment fsync poisons the journal until reopen, as a failed journal fsync did.
  - A panic between a unit's placement and its frame write releases the segment, to recovery only. Before that fix, the exploratory txn race lane hung in TestP1C_CrashMatrix_Segments.
- **Read-only views.** A shared open cannot restore units, so it dry-runs redo. If any unit is pending, `OpenStoreShared` refuses as degraded and `OpenStoreSharedPrefix` flags the view. Before this fix, a txn-mode kill test showed a shared view missing an object that had been acknowledged through its unit after its frame write failed.
  - Cost: after a crash, shared opens fail closed until an owner open (IDEAS D56-V).
- **Scope.** Only object-root commit groups use units: PUT, overwrite, copy and delete. Multipart parts and completion, buckets, prune and snapshots keep the journal fsync.

## Confirmation (rules frozen before inputs; medians of 3, interleaved; DF55 vs txn)
| rule | h56 (GOROOT/src files; engine 28ac049a) | h56b (fresh /usr/share files, seeds; final engine) |
|---|---|---|
| R1 all acked exact, deep verify | PASS | **FAIL as frozen**: 5 of 1500 keys (`+`, `=`, non-ASCII) got 403 in every arm, incumbent included (iobench signer); everything else exact, 15/15 deep verify OK |
| R2 device bytes ≤0.80 (h1c1, h1c16, h2, h3) | **FAIL** 0.727, 0.791, **0.951**, 0.595 | **FAIL** 0.653, 0.735, **0.951**, 0.604 |
| R3 p50 h1c1 ≤0.95; p99 ≤1.25 | PASS 0.819; 0.95–1.07 | PASS 0.743; 0.80–1.08 |
| R4 wall ≤1.05 every cohort | PASS 0.80–0.98 | **FAIL** h4 (2 MiB) 1.063; others 0.73–0.93 |
| R5 split writer within ±10% | PASS 0.998–1.002 | PASS 0.998–1.002 |
| R6 open/verify ≤1.25x+0.05 s | PASS 0.018 vs 0.019 s | PASS 0.017 vs 0.016 s |

- **h2 failure.** The mixed-size cohort carries about 64.6 KB of payload per op, so the 0.80 bound was unreachable by construction; it is kept as frozen.
- **What R2 measured.** Even so, structural bytes per op fell by 3.0–8.7 KB, and device writes per op went from 1.48 to 0.56 (h2) and from 4.07 to 2.04 (h1c1).

## Correctness lanes (DF56 tests rerun on the final engine in root-qualify)
- **Kill lane.** Real SIGKILL at 7 transitions, with 16 writers putting, overwriting and deleting. Acknowledgements were recorded outside the engine.
  - Each image was recovered as it was, and again with every journal byte after the last returned journal fsync dropped.
  - Every acknowledged state was exact, verify -deep was clean, and a second recovery gave an identical namespace and history.
- **Redo cases.**
  - Lost, torn, zero-extended and out-of-order journal pages, plus a torn in-flight unit.
  - Refusals of an inconsistent predecessor and of a gap.
  - A unit forged under the wrong key, a mixed split/txn store, seal binding, out-of-space and EIO segment faults, and a failed frame write.
- **Mutants:** 15 of 15 killed (13 on the pre-fix source, plus M14 and M15 for the panic release).
- **Fuzz:** `FuzzDF56Unit`, 237k execs.
- **Remote:** 36 remote backup/restore, replication and collect tests pass under `ZEROS3_PUBLICATION=txn`. This lane, the compatibility lane and fuzz ran on earlier engine 58e6e3de; only txn failure paths changed after it.
- **Compatibility lane:** see Compatibility above (raw/compat).
- **Not run:**
  - real power loss: this host cannot emulate it, so process kills plus persistence-subset images are the evidence;
  - F24 d4 ENOSPC cut lanes;
  - a full root-qualify under the txn writer;
  - a real cloud provider or MinIO;
  - the 1 Gbit lane.

## Qualification (final engine fa4a44c3; test binary d62a8ec1; production binary 4a43858d, reproducible)
- **fast:** PASS. It first failed on a stale producer table, which was regenerated.
- **Strict root-qualify:** PASS, 2360 = 2112 pass + 248 policy skip. That is +17 DF56 tests, none removed, no status change. No acknowledgement; costs and baseline refreshed.
- **Earlier root-qualify attempt:** on engine 2dcbdee0, it failed only on the kill test's own precondition under load; the test was fixed.
- **Authority:** PASS, hook lane 2003 + 237, native lane 109 + 11; G1 ledger exit 0, 319 tests, 36 invariants. There are two prior-failure acknowledgements, each backed by this batch's own runs under the hook at 4-way load (DF55 vs DF56 test binary):
  - FB03: 12/40 vs 8/40;
  - DF46ColdCarryRefusesDamage: 4/60 vs 2/60.
- **Targeted race:** 79 selected: 75 pass, 4 skip, 0 DATA RACE.
- **Txn race subset:** the crash matrix and concurrency tests, 2 of 2 pass.
- **Static:** gofmt, vet, standard library only, imports unchanged, source map and identity (17 commits, no attribution trailers).
- **Earlier engine 2dcbdee0.** Root-qualify and authority passed on it (raw/qual-engine-2dcbdee0, raw/authority-engine-2dcbdee0). They were rerun because the txn-mode fixes changed the binary.
- **Exploratory txn lane (not a gate).** A race lane under `ZEROS3_PUBLICATION=txn` found the hang above. Its 13 other failures are triaged in the LEDGER:
  - FB-01R tests expect refusals that units now repair;
  - P1C tests assert the two-barrier layout;
  - TestP1C_CrashStateModel's "as-written" snapshot refuses with a unit gap. Its model copies the journal before segments and packs, an image the txn seal binding makes unreachable; the open fails closed (IDEAS D56-Q).
