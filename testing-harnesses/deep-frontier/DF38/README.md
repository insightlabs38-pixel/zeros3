# DF38 · Managed remote repositories, backup protection and collection correctness

**Verdict: DF38_EFFECTIVE.** A store with offloaded packs can now be backed up natively, and its
remote collection keeps every object a registered backup names. F8-002 = F18-006 = F19-011 is closed. On the F8 E2
case, the DF37 binary's `cp -a` backup reads 4/6 and fails `verify -deep`. A `remote backup create` backup survives
the same delete, prune, gc and collect (grace 0 s or 1 s, CLI or online maintenance) and reads 6/6 exactly as a
protected reader or as an independent local restore, with `verify -deep` OK. All 12 frozen correctness rules pass.
Unmanaged filesystem copies remain unprotected, and the CLI, OPERATIONS.md and STATUS.md say so.
Engine `zeros3.go` sha256 `0baac9c6…`, frozen at `34b92e7c`; strict root suite PASS (2209: 1963 pass, 246 policy skip).
[Design](DESIGN.md) · [Method](METHOD.md) · [Frozen rules](FROZEN.md) · [Ledger](LEDGER.md) · [Ideas](IDEAS.md) ·
[Reproduce](REPRODUCE.md)

## Engine changes (section 13g2, standard library only; new store feature `remotemanaged`)
1. **Managed repository** (`remote manage -init|-takeover|-release-hold`). One mutable remote object,
   `meta/registry.json`: sealed canonical JSON with a generation chain, owner epoch and instance, and the list of
   roots. It is written only with If-Match / If-None-Match, which `-init` probes for. A local owner fence
   (`REMOTE-MANAGED.json`, bound to the directory's device and inode) must match the registry before anything is
   deleted. A copied, moved or superseded owner refuses.
2. **Protected backups** (`remote backup create|list|verify|release|restore`). A stopped-store sparse capture
   with an inventory. Every named remote object is verified by one streamed GET, with no upload. Each backup gets
   an immutable root manifest `meta/roots/<id>.zbr` and is acknowledged only once it is registered. Create is
   resumable. Release is explicit, and roots never expire. Restore modes: `reader` (read-only, no remote write
   authority), `local` (recall everything; no remote dependency) and `owner` (takeover).
3. **Collector gate** (`remoteCollectAuthority`, shared by `remote collect` and online maintenance). It checks
   role, binding and hold, then the registry against the fence, then every manifest. Any doubt means zero
   deletions. Protected keys are never deleted, and bundles are kept whole. Unmanaged stores still offload but
   never collect. Legacy stores get a collection hold until their copies are adopted (`backup create -from`).

## Results
| check | DF37 (before) | DF38 |
|---|---|---|
| F8 E2 backup after delete+prune+gc+collect | 4/6, verify FAILED | 6/6 reader, 6/6 local (remote stopped), verify OK |
| unmanaged store, `remote collect` | deletes 2 bodies | refused, 0 deleted |
| damaged/rolled-back/foreign registry or manifest, list/GET faults | n/a | 16 cases, 0 deletions |
| crash at each create/release/init/takeover step (16) | n/a | converge, never a protected deletion |
| DF37 binary on a managed store / artifact / restore | n/a | refuses before any data change |
| mutants (protected set, registry validation, fence, role, F14 gate) | n/a | 5/5 killed |

Economics (wire-counted; raw/e1_e4_economics.txt, raw/e5_metadata_scale.txt):
- **E1 create:** one GET per object (12 objects, 12.9 MB read), 2 metadata PUTs (≈2 KB), 0 payload PUTs. The
  artifact took 12.9 MB apparent and 213 KB allocated: stubs stay sparse, and caches are not captured.
- **E2 collect:** 2 GETs + 2 LISTs without roots, plus one manifest GET per root (1-3 roots: +1-3 GETs, ≤5 KB).
- **E3 retained payload:** 1.19x, 1.39x and 1.59x of the live bytes with 1, 2 and 3 overlapping roots under
  churn. Each release reclaims its share, back to 1.00x after the last one. DF37 kept 1.00x, but that was unsafe.
- **E5 metadata scale:** 10^4 / 10^5 / 10^6 ids per root give 0.73 / 7.3 / 73 MB manifests and 1 / 11 / 111 ms
  to decode. Merging three half-overlapping roots takes 0.02 / 0.19 / 2.7 s and allocates 7 / 73 / 725 MiB.

## Limits
Backup create needs a stopped store (it is serialized with `serve` by the store lock). The endpoint must enforce
conditional writes. An adversary with bucket write access, and objects deleted outside ZeroS3, are out of scope.
Crash tests use in-process hooks. Subprocess-kill and ENOSPC lanes were not run (IDEAS).

## Qualification (raw/qualification.txt)
Strict Q1 root-qualify PASS (run 20261205T002533Z). It took one acknowledged rerun of a pre-existing P1B crash-matrix
check that failed once under load and did not reproduce in 660 reruns on DF38 or DF37 (raw/p1b_flake.txt). The
earlier run was refused only for two unregistered opt-in lanes, now in skip-policy.tsv. Costs and baseline were
refreshed. Targeted race on 89 tests: 0 failing. 1.25M fuzz executions with no failure. Reproducible
CGO_ENABLED=0 build; standard library only. main is unchanged.
