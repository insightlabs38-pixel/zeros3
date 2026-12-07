# DF49: incremental authority graph and bounded maintenance

Status: in progress (draft README; verdict at close).

## Question
Can a low-change scheduled maintenance pass cost what changed (D48-I1/I2, D43-I5/I6) instead of what exists,
without widening the DF48 damage boundary or any DF38-DF48 safety contract?

## What was built (zeros3.go)
- Live graph (D49-D1): exact refcounts of manifests, chunks and manifest UUIDs across online marks, advanced from
  a namespace key log against the previous mark's immutable capture; closures read only when a manifest count
  crosses zero; transient roots per mark; any irregularity falls back to the full scan in the same pass.
- Kept proof work (D49-D2): journal and snapshots every mark, newly live/loose/transient chunks checked, one
  rotation slice (1/8) of live manifests re-read and audited against the counts, one slice of namespace pages.
- Incremental pack usage (D49-D3): per-pack live counts advanced by the digests that changed liveness and the new
  locator levels; full walk after retirement, persisted levels or rebuilds.
- Explicit passes audit (D49-D4): full scan as before; the graph follows by its delta and must equal the scan.
- Snapshot deletion subtracts kept roots (D49-D5); a per-worker pack handle cache (D49-D6).

See DESIGN.md (mechanism), LEDGER.md (decisions and evidence), FROZEN.md (confirmation), REPRODUCE.md.
