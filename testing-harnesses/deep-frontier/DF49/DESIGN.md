# DF49 design: incremental live graph and pack usage

## What a scheduled mark computes now (`graphMark`, zeros3.go section 12)
- State (`liveGraph`, process memory, never persisted): refcounts per manifest digest (roots naming it: current
  objects, retained versions, snapshot entries), per chunk digest (closure entries of live manifests naming it,
  with its length), per manifest UUID (roots naming it: loose manifest files are named by UUID); the snapshot set
  with a SHA-256 fingerprint per snapshot; the namespace capture of the mark it describes; the loose-chunk list
  and the pack set of the last full chunk check.
- Root delta: `objSetCK`/`histSetCK` (the only two namespace mutation points, under `mu`) log the key. `maintBegin`
  captures the views it already takes (overlay snapshot blocks, frozen overlay, generation table with a held
  reference) and takes over the log, numbered. A mark looks each logged key up in the previous capture (old
  roots) and its own (new roots). Captures are immutable (copy-on-write overlay blocks; entries never mutated in
  place; frozen overlays never written), so the old view is exact across consolidations.
- Closures: a manifest whose root count reaches or leaves zero is read and must hash to its key; the closure of
  content-addressed bytes is fixed, so subtraction removes exactly what addition added. Counts are validated before
  anything changes (underflow, overflow, conflicting lengths); then applied under the graph's lock.
- Transient roots per mark: manifests of journal frames after T0, multipart parts.
- Fresh every mark: journal validation; snapshot files read and parsed; chunk checks of newly live, transient and
  loose live chunks (all live chunks after any pack left the locator); one rotation slice (DF48: `sha[0] % 8`) of
  live manifests re-read, each closure chunk required to be counted with its length; one slice of the namespace
  generation's pages read past the page cache and validated row by row.
- Snapshots: a new snapshot's roots are added; while the graph keeps at most 2^18 snapshot roots (64 B each) it
  keeps each snapshot's (manifest digest, UUID) list, and a deleted snapshot subtracts exactly that list (its
  fingerprint was checked every mark while it lived). A changed snapshot, or a deleted one whose roots were not
  kept, rebuilds.
- Explicit passes: when a graph exists, the pass marks by the full scan exactly as before (every manifest read,
  every chunk checked); the graph is advanced by its delta without its own reads and must then equal the scan's
  live set (chunks with lengths, manifests, UUIDs), or it is dropped. Without a graph the explicit pass builds it
  from its scan. Only delta marks advance the rotation, so every slice comes round within 8 of them.
- Fallback: any irregularity (log overflow or gap, snapshot changed or dropped unkept, read failure, count anomaly, chunk
  check failure, rotation mismatch, authority/representation appearing) drops the graph and the same pass runs the
  full scan, which reports damage exactly as before and, when clean, rebuilds the graph.
- Admission: online passes of a store with no authority bodies, no representation roots and no placement
  observer. Verify, repair, offline GC and every other store use the full scan unchanged (the DF48 memo still
  serves scheduled passes of non-admitted stores).
- Concurrency: only the mark changes the graph (under maintMu and the graph's write lock). The epoch's published
  live set reads the graph under its read lock (mpin from writers); the pass reads it unlocked.

## Incremental pack usage (`maintPackUsages`)
- Per-pack live record counts (all packs, open ones too) are kept with the locator snapshot and transient set they
  describe. A pass re-evaluates only: digests whose graph count crossed zero since (parity sets kept by the graph),
  old and new transient digests, and every record of an in-memory locator level the old snapshot did not have (new
  records, merges). For each: subtract its old contribution (old snapshot's `best`, old liveness), add the new.
- Full walk instead on: retirement (gone set changed), pack table changes, persisted locator levels, graph rebuild,
  or more than max(4096, live/4) digests to re-evaluate. Usage only plans; condemnation re-derives from the packs.

## Pack handles
- Each maintenance worker keeps up to 8 pack files open (was 1), dropped together when the pack snapshot changes:
  graph reads in digest order alternate among packs and reopened a file per record.

## Lifecycle and cost
- Derived only: a restart, a graph drop or Close loses it (Close releases its generation reference). The log is
  bounded by `graphLogCap` (2^18 keys); beyond it the next mark rebuilds. One previous capture is held between marks:
  overlay blocks are shared with the live overlay; after a consolidation the replaced generation file stays open
  (not on the namespace path) until the next mark.
- Memory: 33 MiB at 200k single-chunk objects (`graph_bytes`), vs the DF48 memo's ~415 B per manifest; the pass no
  longer builds per-pass digest tables or UUID string maps.
- Not O(changes): the rotation slice (1/8 of live manifests read per mark, the DF48 damage bound), loose-chunk
  stats, journal validation and snapshot reads, and the full walks/rebuilds listed above.
