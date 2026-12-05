# F21 step 1 rules (frozen before any package content was downloaded)

Frozen 2026-12-05 at about 10:38Z, before the first tarball fetch. Source pin a87a40f (DF39 close). Parent: F20 close
3430fd26, `F21_GATE.md` step 1.

## Question
When a maintenance-line release arrives after its natural delta base was pruned, how many more stored bytes does it
cost than if the base had been kept, given everything that is still live? (a) natural base kept, (b) best live
base only, (c) CDC only. The optimizer, not this harness, chooses bases in (a) and (b).

## Layout modelled (and only this one)
Package-level keep-last-2: a cleanup keeps the two most recently published stable versions of a package and deletes
the rest (the F20 lines probe rule; no prerelease versions). Keys are member paths inside the tarball (first path
component stripped); a release puts each member as a new version of its key. Per-key keep-last-N is not modelled.

## Arrival set
Every stable release of react, express, typescript, protobufjs and axios whose natural base (highest stable version
below it published before it) is not among the two most recently published stable versions before it: 97 arrivals.
An arrival is skipped (logged, never substituted) if the registry no longer serves any of its versions. Known now:
axios 0.30.4 (0.30.4 and 1.14.1 not served), so 96.

Members: every file of the tarball, except typescript, where only `lib/typescript.js` and `lib/tsc.js` are used
(sampled members; a typescript version unpacks to about 46 MB). Every tarball is checked against the registry's
sha512 integrity; every member is recorded with its SHA-256.

## Lanes per arrival (fresh stores, pristine a87a40f engine, plan cache off)
- BASE: put L2 then L1 (the two live versions, oldest first). Maintenance, measure A0. Put v. Maintenance, measure A1.
- RES: put b (the natural base) then L2 then L1; a path of b that neither L1 nor L2 has is deleted right after its
  put, so b is history only, never a current version. Maintenance, measure R0. Put v. Maintenance, measure R1.
- CDC: put v alone. Maintenance without optimize, measure P_cdc.
Maintenance = `authority optimize -apply`, `gc -apply`, `repack -apply -recompress -max-live-percent 100`,
`compact`, `gc -apply`, each a separate process. A measurement is the store's allocated bytes (st_blocks) without
the plan-cache and remote-cache directories. Read-back after the final maintenance of every lane: every current
and history version of every key, full SHA-256 against the model and the manifest. Any mismatch is a finding.

## Quantities
G_live = A1 - A0 (b), G_nat = R1 - R0 (a), C = R0 - A0 (cost of holding b given what is live), net_after = A1 - R1,
G_cdc = P_cdc (c). L_v = logical bytes of v's members whose bytes differ from the same path in L1 and in L2 (the
bytes the arrival brings); L_all = all of v's members. CPU = child user+sys CPU of every maintenance process.
Times from registry publish times: T_before = t(v) - t(prune of b) (b is pruned when the second release after it is
published), T_after = t(v pruned) - t(v), or until 2026-12-05 if v is still within the newest two.

## Stop rule (step 1 decides; nothing beyond it is authorised without this result)
1. Headroom: S = sum(G_live - G_nat) / sum(L_v). If S < 1%, close NEGATIVE.
2. Byte-time: B = sum(net_after * T_after - C * T_before) in GiB-months, dCPU = sum(CPU_RES - CPU_BASE) in CPU-hours.
   Panel r (cost of 1 GiB-month in CPU-hours) in {0.1, 0.5, 2, 10}; V(r) = r * B - dCPU. If V(r) <= 0 at every r,
   close NEGATIVE.
Otherwise step 1 leaves headroom and step 2 (bounded reservoir, fresh holdout) may start if capacity allows.
Both are hindsight-favourable to retention: only bases that are later used are held (no wasted holds), and the
denominator leaves out members identical to live content. S is also reported against sum(G_live) and sum(L_all).
