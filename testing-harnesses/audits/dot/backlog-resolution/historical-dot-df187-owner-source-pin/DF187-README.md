# DF187: one owner's prefix, with all its versions, taken to another store

Baseline research/next a0aeb32a (DF180-DF183, engine dcbaf793). Integrator of DF184-DF187 (integration and gates: last sections). MB = 10^6 bytes.
Host: 4 vCPU, 15 GiB, ext4, Go 1.27.5. DF38, 121, 142, 143, 151, 158, 163, 179-183 and the current source were used.

## What was missing (cost map on the pin)
- Snapshots, volumes and trees leave a store one by one. **The retained versions of a bucket or prefix left only with the whole store** (copy, handoff, backup), and so
  with everything of everyone else in it. `replicate` and snapshots carry the present state; a client that writes the versions again gives them new IDs and times.
- The one exact way was: stop, copy the whole store, delete and prune everyone else in the copy, `gc`, `repack`.
- Separate stores per owner avoid that, at 1.7 times the CPU of one store and no shared content (DF182's measurement). Not repeated.

## What was built (zeros3.go, section 15n2; docs/OPERATIONS.md "One owner's bucket or prefix, with its versions")
1. **`archive create -scope s3://BUCKET[/PREFIX]`**, from a stopped store or a running server: objects, every retained version with ID, time and reason, and the scope's
   snapshots, at one instant. A new root kind `history` in the archive of DF158, so deduplication, bases, verification, repair, `cat` and the Python reader inside work on it.
2. **`archive import`** repeats every key's past in ordinary journal frames that carry the versions as they were. **No store format or feature is new**; the pin's build
   reads the result, `verify -deep` included (raw/compat.txt). An import that was cut, or a later archive, goes on from what is there. Anything else in the scope is refused before a write.
3. **`-plan`**, the inventory: versions, objects, exact content, what is left out, and `state_sha256`, a digest of objects and versions that is equal in two stores only if the scope is.

Unsupported, and said so under `left_out`: multipart uploads in progress, snapshots of more than the scope. Volumes and trees belong to no bucket. An import needs its store stopped; nothing is
deleted at the source; `-base` needs the source stopped. This is no access boundary: there is one credential.

## Defect of the pin, fixed
**One `DeleteObjects` request with 1000 keys of about 500 bytes failed and left the journal refusing every later write until a restart.** The frames of one group had to fit one publication unit (256 KiB).
A larger group now takes two barriers instead of one. Found when the held-out set's second owner did not import (`TestDF187LargeGroup`).

## Results (held out, code/HOLDOUT.md; raw/held.jsonl; medians of 3; one bucket of 187 MB with 4 owners; every version and object compared)

| | Jinja2: 221 versions, 93 objects | Django: 5969, 6996 | NumPy wheels: 1, 1 |
|---|---|---|---|
| content of the scope, MB | 4.0 | 92.4 | 24.3 |
| plan | 0.05 s | 0.34 s | 0.04 s |
| **archive and import, lzma**: s, MB moved | 0.7, **0.34** | 8.7, **11.5** | 0.23, 24.4 |
| **the same, gzip** | **0.22**, 0.73 | **1.8**, 19.2 | 0.21, 24.2 |
| copy the store and carve | 2.3, 187 | 7.3, 187 | 1.9, 187 |
| client writes the versions again (new IDs, times) | 0.16 | 3.6 | 0.22 |
| space in between: gzip / carve, MB | 2.1 / 187 | 50 / 187 | 49 / 187 |
| new store: import / carve / client, MB | 1.4 / 0.7 / 4.3 | 30.9 / 17.5 / 102.6 | 24.3 / 24.6 / 24.5 |
| next release on the first archive: MB, target stopped | 0.09, 0.12 s | 1.8, 1.2 s | 15.4, 0.09 s |

**Expectations.** Met: 1, 2, 6. **Missed:** 4, a plan of Django takes 0.34 s, not 0.1, as it reads each of 13 000 manifests twice; 5 for Jinja2, whose next release takes 0.27 of
the first archive, not 0.25 (Django 0.16); of 3, lzma was to be slower than carving and is for Django only.
**Deviations.** The engine changed once after the data was fetched, for the defect above; Jinja2 was measured again. The set's third owner, cryptography, has no wheel of the names that the script looks for;
NumPy, in the set already, took its place. Its two wheels share a third of their bytes in chunks.

- 100 000 keys with 3 versions each, 7 bytes a piece (synthetic): plan 8.6 s, archive 10 s, import 16 s, 1 GB of memory at the import, 63 MB of file, nearly all of it metadata.
- **Negatives.** A repacked copy is about half the size of an imported store until that is repacked too. Holding the export's request in the maintenance epoch did not protect pruned
  versions, because a pass takes records out of the locator before it waits; the adverse test showed it. Now no pass starts while a server writes a scope. A slow receiver therefore delays reclamation.
- In a store whose chunks were retired, archives found a chunk through an index of what is live, rebuilt after every write and blind to what was pruned. They now use the place the plan saw.

## Limits
- One host, local file systems, cuts at hooks; no power loss. Import and plan hold the scope's metadata in memory. The catalog of a history is written whole each time, also with `-base`.
- A source that pruned all of a key's versions since the last import cannot be continued; the import says so.
- Tests: raw/tests.txt. Planted defects: raw/defects.txt.

## Integration of DF184, DF185 and DF186
All three were READY on the common pin with released leases; merged heads 3c9fb1dc, 3e5a6168, 39dcd66a. Each keeps its own report. Every line a branch added was looked for in the result; what is missing was reconciled as follows.
- **Allocations.** All but DF185 had taken section 16zn. Now DF187 15n2, DF184 16zn (`owner`, `/_zeros3/v1/owner`, `/_zeros3/owner/`), DF185 16zo (`usage`), DF186 16zp (`budgets`, `/_zeros3/v1/budgets`, `QuotaExceeded`).
  No store feature, format field or root kind is new; the archive feature `history` is.
- **Two repairs of one defect.** DF184 split a too large commit group into halves, this branch gives it two barriers. The second is kept: a group is judged once, which budgets need. DF184's test of it stands.
- **An owner's archive lost older versions**, as its report says. `owner archive` now takes each bucket's history as it was at the checkpoint, though clients write on (`archive create -history SNAPSHOT`); `owner restore` puts it back, under
  another bucket name too; `restore -detached` refuses it unless `-drop-history`, as `detach` does. `owner delete -archived` accepts an attached owner if the file has it as it is now. So an owner moves whole, without `detach`.
- **Budgets can name an owner** (`owner:NAME`). The scope has its buckets before a new one exists, and loses them when they are released or detached. A scan that such a change overtook is repeated; before, the scope stayed unmeasured until a request was turned away.
- **`usage` reports recorded owners** as `owner:NAME` unless a file names others.
- **Below an owner's path** the new parameters `scope` and `history` are checked: they would have let another owner's bucket out.

`TestDF187GroupLifecycle`: an owner with buckets, volume, tree and snapshots beside a neighbour that shares content with it. Its budget follows its buckets and refuses; **the plans of its buckets and the budget's scan give the same number of bytes**, and
accounting has these, its volume and its tree, with the shared 300 kB not exclusive; it is archived while written, restored elsewhere after a cut with every version equal, measured there at the same number, and deleted at the source only by an archive that is current.

Not supported: online restore, versions of a detached owner, budgets for volumes and trees, a budget per owner beyond its buckets. One credential reaches all of it: none of this is access control.
On the integrated engine Jinja2 and Django gave the same bytes and times within a tenth (raw/held_integrated.jsonl, one round).

## Gates (raw/gate.txt)
Commit ab76a5b7, engine 3ffafc0f; the commit after it holds only this report. Each gate was started once, one after the other, and both are clean.
- **`scripts/validate.sh fast`: exit 0, 260 s**; 2962 selected, 2670 pass, 292 skip, 0 failing.
- **`scripts/validate.sh authority`: exit 0, 1121 s**; 3346 selected, 3064 pass, 282 skip, and natively 125 selected, 114 pass, 11 skip; 0 failing, 0 unexpected skips.
- 305 of 3471 tests have no recorded cost (8.8%); the limit is 10%. Not run: race lanes beyond the named tests, root-qualify, qualify.
