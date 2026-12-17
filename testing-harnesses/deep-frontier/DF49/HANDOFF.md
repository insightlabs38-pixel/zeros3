# DF49 handoff

## Correction carried from DF48
- The DF45-48 HANDOFF row for DF48 ("compact arena", "~200 B per manifest after the compact layout") describes
  the rejected h48b compact memo. The engine at the DF48 close keeps the plain-map memo (~415 B per manifest);
  DF48 README/LEDGER are right. DF49 replaces that memo for admitted stores and keeps it for the others.

## Implemented contract (zeros3.go)
| what survives a transition | identity / trust domain | lifetime and purge |
|---|---|---|
| live graph across online marks: exact refcounts of manifests, chunks and manifest UUIDs; previous namespace capture; snapshot fingerprints and kept roots | closures of content-addressed manifests (a manifest is read and hashed whenever its count reaches or leaves zero); namespace deltas from the two mutation choke points against an immutable capture; admitted only without authority bodies, representation roots or a placement observer | in-process only, never persisted; dropped on any irregularity, restart, Close, log overflow (2^18 keys) or audit mismatch; rebuilt by the next full scan |
| per-pack live counts | the locator snapshot and transient set they were counted against | recounted fully after retirement, persisted levels, pack table change, rebuild or a large delta |

## Proof work kept every scheduled mark (the DF48 damage boundary, not widened)
- Journal validated and snapshots read every mark; newly live, transient and loose chunks checked; all live chunks
  after a pack left the locator; one rotation slice of live manifests re-read (hash, decode, counted closure) and
  one slice of namespace pages read past the cache; explicit passes read and check everything and audit the graph.

## Event and invalidation interface (DESIGN.md has the detail)
- Advances the graph: namespace keys logged by objSetCK/histSetCK (puts, copies, deletes, prune, restore,
  consolidation, multipart completion), snapshot publish (add roots), deletion of a kept snapshot (subtract its
  roots), transient roots re-derived each mark (journal frames after T0, multipart parts).
- Drops it (the same pass full-scans, then rebuilds): log overflow (2^18 keys) or sequence gap, changed snapshot or
  unkept snapshot deleted, read/hash/decode failure, count underflow/overflow/length conflict, chunk check
  failure, rotation audit mismatch, explicit audit mismatch, an authority body, representation root or placement
  observer appearing, restart, Close.
- Pack usage: incremental on graph parity flips, transient changes and new in-memory locator levels; full walk on
  retirement, pack table change, persisted levels, rebuild or a delta above max(4096, live/4).

## Owner decision requested
- The DF48 damage bound (each live manifest and namespace page re-read within 8 marks; loose chunks stat'ed every
  mark) is kept unchanged and is now 55-75% of a 200k low-change pass. It has no wall-time bound, and it is not
  fresh global proof (DF48 DESIGN). Cheaper rotation (D49-I3) or loose rotation (D49-I6) would change it; DF49
  did not.

## Ranked next experiments
1. D49-I1: closures keyed by (manifest, authority generation, representation root), with authority/representation
   mutations logged at their choke points; oracle per step on the hook lane, where the graph is never admitted now.
2. D49-I3 (after the owner decision): time/byte-budgeted rotation with the same worst-case latency; measure
   detection latency in passes and the 200k/1M no-op.
3. D49-I4/I7: bulk-rewrite cost (1M rebuild 38.0 vs 32.0 s, heap peak 706 vs 368 MiB; 35% rewrite 1.38x on tiny).
4. D49-I2: usage across retirement from the retired packs' indexes.

## Open (IDEAS.md)
- D49-I1 authority/representation stores (closures over mutable records), D49-I2 usage across retirement,
  D49-I3 cheaper rotation (owner decision: the damage bound now dominates a low-change pass), D49-I4 rebuild cost
  after a full rewrite, D49-I5 persisted checkpoint. Carried: D48-I3 precise purge, D48-I5/D43-I8 streaming
  protected set, D48-I6.

## Duet evidence at close (audit/df-f7-f14 0ce35504: F22 COMPLETE, F23 active; read only, nothing imported)
- F22-005 (GET opens the segment per request) and F22-006 (repack opens the source pack per live record) ask
  for a DF49 recheck: unchanged by DF49. The 8-slot `packHandles` serves only mark and chunk-check readers
  (analyzeManifest, checkChunk); GETs and the repack copy loop do not use it. Extending it there is a separate
  measured change (F22 strace lanes as the oracle).

## Debts carried
- FB03 hook-only flake (DF40-DF49; DF49 qualification acknowledged it again: DF48 17/40, DF49 16/40 under the
  hook, normal 0/40) - the "not readable outside the retired packs" retire check under the hook deserves a
  diagnosis of its own. TestP3_RealKillDuringMaintenance load-sensitive calibration (DF37, acknowledged in DF49
  root-qualify). TestB4InFlightPutAcrossPass race-lane flake (DF48 11/120, DF49 7/120). D47-I7 test-only race,
  DF46ColdCarryRefusesDamage hook flake (DF48 raw/flakes).
- Mutant M10 (new in-memory locator level records ignored by incremental usage) survives: no reachable case found
  that adds a primary without a parity flip; the redo is kept as a guard.
- No real-cloud or WAN lane; remote paths unchanged by DF49. No format change.
