# DF49 LEDGER

## Claim
- Run token: d8beaaafe6668f0061c17e8efcecf270 (32 hex, expansion checked before the claim commit)
- Claimed: 2026-12-07T05:20:23Z, lease until 06:05:23Z (claim 441483e3, verified on the remote); heartbeats
  every 10-15 min with the same token.
- Source: research/next 3ab035dd (DF48 close, DF48_PARTIAL), engine `zeros3.go` 2c18b77d. Toolchain go1.27.0
  (go.mod). Host: 4 vCPU, 15 GiB, 60 GiB scratch.
- Frozen main 2ac9caba60cc050a595cefef7b791aa718803c0e untouched. Audit branches read only: audit/df-f7-f14 at
  b965e7f6 (F21 close; no later Duet commit at claim), audit/dot 7364452a.

## Reconciliation
- DF48 closed PARTIAL: mark memo (scheduled passes reuse verified closures, 1/8 re-read per mark), lean analysis,
  gate inputs; h48 R6 (resident heap +75 MiB at 100k) failed; compact memo h48b rejected. The DF45-48 HANDOFF row
  for DF48 says "compact arena" and "~200 B per manifest after the compact layout": that describes the rejected
  h48b, not the live engine (README/LEDGER are right: the live memo is the plain map, ~415 B per manifest).
- DF48 strict normal 2286 = 2038 + 248 skip; authority hook 1929 + 237, native 109 + 11; G1 PASS.
- Open items carried: D48-I1 (O(changes) mark), D48-I2 (incremental pack usage), D43-I5/I6, D48-I5/D43-I8
  (streaming protected set), D48-I3 (precise purge), D48-I6/I7.

## Phase A (DF48 engine, `raw/phaseA`)
- 200k x 1 KiB (segments), scheduled passes with the memo: no-op 0.80-0.93 s CPU, 223 MiB allocated; 1/1000,
  1/100 and 1/10 changed cost 0.91, 1.01, 1.18 s: flat in the change count (`df48-reuse-200k.tsv`).
- No-op CPU profile (`df48-noop-200k-cpu.txt`): the fresh 1/8 slice's reads 24%; merge 30% (string maps of
  manifest UUIDs, memo keep, authority/representation observe); pack usage 11%; chunk checks 6%; the rest GC and
  enumeration. The mark enumerates every root and rebuilds every table each pass whatever changed.
- Attribution of the principal residual: enumeration + merge + per-pass tables (the memo removed decoding, not
  enumeration). Its premise: a pass learns what is live only by visiting every root.

## Decision ledger
- D49-D1 (adopted, native): incremental live graph. Root delta from a namespace key log (two choke points,
  objSetCK/histSetCK) against the previous mark's immutable capture; exact refcounts per manifest, chunk and
  manifest UUID; closures read only when a manifest count crosses zero (content-addressed, so a subtraction
  removes exactly what was added); transient roots (frames after T0, multipart parts) per mark; any irregularity
  falls back to the full scan in the same pass. Replaces the DF48 memo for admitted stores (no authority bodies,
  no representation roots, no placement observer); the memo still serves the others.
- D49-D2 (adopted): the DF48 damage boundary is kept, not widened: each mark re-reads one rotation slice of the
  live manifests (now also an audit: every closure chunk must be counted) and one slice of the namespace
  generation's pages (bypassing the page cache); journal and snapshots are read every mark; newly live and loose
  chunks are checked every mark, all chunks after any pack left the locator.
