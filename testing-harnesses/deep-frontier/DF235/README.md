# DF235: recovery plans, and the integration of DF232-DF235

Integrator of DF232-DF235, sole gate owner and publisher. Pin research/next 7db1c913 (DF228-DF231). Host 4 vCPU, 15 GiB, Go 1.27.5, one
disk, loopback. **Separate directories and processes here are not independent hardware; tested losses are no durability figure.** MB =
10^6 bytes. Read: 15n/15n2 archives, 16j-16j4 protection, 16zr restore, 16zl3 followers, 16zn owners, 16zs2 rules; DF156, DF158,
DF187, DF191, DF196, DF201, DF203, DF230 reports; LESS and TapeOBS (FAST26: metadata kept off the medium and rebuilt from catalogs on
each; repair reads), Ceph's EC docs (profiles fixed at creation, metadata kept replicated beside EC data).

## What was missing (cost map on the pin; raw/lab.txt)
Every independent copy restores content, and some of the store with it. An archive of the bucket's history, its trees and the owner's
record, repaired from its recovery file and imported into a fresh store, gave all 559 versions and every tree generation back exactly,
and **a store that behaves otherwise**: S3 clients saw no versions, no lifecycle rules ran, the owner was detached (a new store ID), no tier
policy, no protection. Nothing said so before or after the restore, and nothing said which retained roots a copy lacks. Domains (DF156)
give all of it, at their generation, for stores in domain mode. Compared: (a) recovery plans; (b) a whole-store archive kind (DF234's
format); (c) one bucket out of a domain generation (DF191 rejected it). Selected (a).

## What was built (zeros3.go 16zr2, `zeros3 recovery plan|run|check|discard`; OPERATIONS "Recovery plans")
- **plan** reads a store (also while it is served: a shared open) into one self-checking JSON file (its own SHA-256): every snapshot,
  every volume and tree generation, every bucket's history with its commitment (descriptor SHA-256, root commitment, history digest);
  settings (buckets with creation instants, versioning, rules, owners and their buckets, tier policy, protection with DF232's classes);
  the sources given (archives by ID, DF234 media sets, the store's domain generation) and which roots and which buckets' settings each
  holds. `uncovered` and `from_the_plan` say what no copy holds; `classes` is DF232's receipt of the store's own protection.
- **run** restores into NEW.recovering/store from archives, media or domains, sets from the plan what the sources lack, attaches
  owners whose buckets are all back with their creation instants (`ownRehome`), puts protection and classes back (beside the store, or
  on `-protect-domain`), checks, and renames to NEW only if nothing differs. A source's value that is not the plan's is reported, never
  chosen; a bucket whose history no source has is reported missing, not made empty. Reruns go on; another plan's staging is refused;
  `discard` removes a staging directory and nothing else.
- **check** compares any store with a plan: missing, different, extra (newer, or written by the restore, such as an owner's record).

## Incumbent and integrated workflow, equal requirements (raw/lab.txt; 3 revisions of this repository, 187 files, served store)
| | archive + recovery file + copy, import | the same + plan, `recovery run` |
|---|---|---|
| copies kept | archive 5.74 MB (21.8 s, lzma), recovery file 0.82 MB (0.44 s), copy 0.08 s | + plan 3.4 KB, 0.05 s |
| media copy with 3 damaged 64 KiB runs | repaired byte for byte from the recovery file, 0.11 s | same |
| restore | 0.67 s, 9.91 MB | 0.66 s, 9.91 MB, no extra staging (the staged store is renamed) |
| against the plan | **5 differences**: versioning, rules, owner detached, tier policy, protection | same; owner attached; protection k=16 m=2 |
| independent | versions 559/559, tree head = git archive, objects = git archive | same |
| reads of all 187 objects, 3 rounds | source 0.21-0.33 s, p50 0.68-0.98 ms | recovered 0.24-0.41 s, p50 0.70-1.12 ms |
After DF234 an archive carries versioning and rules too: the plain import then differs in 3 (TestDF235RecoveryArchive). Plan of a stopped
store of 100 000 keys x 2 versions: 1.0-1.3 s, 259 MB allocated (raw/scale.txt). No timing here is a device's.

## Integration (one tree; allocations)
Merged DF234_READY dc19df41 (15n3 media sets; settings in archives and owner checkpoints), DF232_READY b27dfd8d (16j5 classes; parity rows),
DF233_READY d8903dc9 (repair in place; remote stores' metadata), all on the pin, released, identity clean. Conflicts: the generated source
map (regenerated twice: rows 15n3, 16j5, 16zr2; toc_check 136 PASS), OPERATIONS (both sections kept), and `protCapture`, where DF232's
parity maps and DF233's `remote` are both fields now. DF234's `archiveSettings` feature name met a DF235 helper: renamed DF235's.
Regenerated once: producer source, 24 test costs (-add-costs; none changed). STATUS: a recovery-plan row and line.
- **Interactions found and wired:** a plan reads DF234's history settings and stops asking the plan for them (`from_the_plan` drops versioning
  and rules); DF234's media are sources as archives are (planned from one medium, restored from two of three); a plan carries DF232's classes
  and `run` sets them again, and lists DF232's receipt of the store's own protection; DF233's in-place repair works on a pack that a class
  shapes (TestDF235GroupLifecycle: one damaged byte, only its slices written). DF233's remote stores now have generations, which
  `protect restore` and so `recovery run -domain` restore (DF233's TestDF233RemoteRestore; not run through a plan here).

## Supplementary outcomes (whole group)
- **DF232** (DF201's metadata copy overhead): parity rows for open segments: generation 3.0 -> 1.78 MB, 26% -> 16% of store and sets on
  DF201's lab. **The 8% target is not met** (journal copy, superseded pieces); DF232 README.
- **DF233** (metadata protection and repair for remote stores): done; repair answers mended, `unavailable` (could not ask) and `missing`
  (the bucket says it has not the object); TestDF233RemoteMetadata, RemoteAnswers, RemoteRestore. DF233: 14 of 17 planted defects caught.
- **DF234** (versioning and rules through archives and bundles): whole-bucket histories in archives and owner checkpoints carry them,
  fenced by archive feature `settings`; bundles hold no bucket, so none to carry. Qualified here by plans: TestDF235RecoveryArchive and
  the composed test (the copies bring them; the check finds them equal).
- **DF235** (operational configuration in independent recovery): the plan's check covers content, every generation, versions and the
  settings; DF230's follower state and DF234's archives are qualified against plans (TestDF235RecoveryFollower: bucket history, creation
  instant, versioning and rules equal to the source's; TestDF235RecoveryArchive). What no copy carries (owner attachment, tier policy,
  protection and classes) is set from the plan and checked; a store that still differs is never published.

## Proof and gates (raw/tests.txt, raw/defects.txt, raw/gate.txt)
DF235 tests: Archive (a plain import differs; edited plan; a run cut after the sources, rerun; a root no copy holds; another plan's
staging; a copy without the bucket; discard), Domains (unprotected accepted; a source's other rules reported, not overwritten), Follower,
GroupLifecycle. 9 of 9 planted defects caught. Gates on candidate 7151b02b (raw/gate.txt), once each, in order: **fast PASS**
(3028 pass, 292 skip, 0 failing, 569 s; 309 of 3320 without a recorded cost) and **authority PASS** (retired 3522 pass, native 114 pass,
0 failing, 2325 s). Both took about 2.5 times DF231's CPU for the same suites; pin and candidate time alike on this host (A/B there).

## Limits
A plan of a serving store is exact per root, not one instant (IDEAS). Budgets (a `serve` file), followers, pools and replicas are of a
server and are not in it; open uploads are counted and lost, as by any archive. Settings are applied only where a source lacks them.
