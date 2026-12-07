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

## Open (IDEAS.md)
- D49-I1 authority/representation stores (closures over mutable records), D49-I2 usage across retirement,
  D49-I3 cheaper rotation (owner decision: the damage bound now dominates a low-change pass), D49-I4 rebuild cost
  after a full rewrite, D49-I5 persisted checkpoint. Carried: D48-I3 precise purge, D48-I5/D43-I8 streaming
  protected set, D48-I6.

## Debts carried
- FB03 hook-only flake (DF40-DF48), D47-I7 test-only race, DF46ColdCarryRefusesDamage hook flake (DF48 raw/flakes).
- No real-cloud or WAN lane; remote paths unchanged by DF49. No format change.
