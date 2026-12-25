# DF175: a build cache for the go command, kept as generations of a file tree

Baseline research/next 11517b73 (DF168-DF171, engine 2a7608a9). Integrator of DF172-DF175. MB = 10^6 bytes.
Host: 4 vCPU, 15 GiB, ext4, Go 1.27.5. "Atlas" R9/F2/P4 and F56 are in no branch; DF106-121, 130, 150-171 and the current source were used.

## What was missing (cost map on the pin; golang.org/x/tools, four releases, 448 MB of cache)
- The store itself is fine: the four caches as one tree take 395 MB, 77 after a repack. **There was no way in or out while the server runs**: trees are written offline only.
- What remains over S3 is the whole cache as an archive in both directions for each job, or one object per entry, which nobody can trim without breaking actions off their outputs.
- Bulk fetches were never compressed. Uploads that came as DEFLATE were decoded, stored raw, and coded again by every later repack.
- The chooser of the native stream times a 4 KiB probe, and left 36% of compressible bytes raw at 100 Mbit/s, where the encoder makes 94 MB/s.

## What was built (zeros3.go: 16zf; the native stream; bulk fetch)
1. **`zeros3 gocache run`**, a program for `GOCACHEPROG`. Action key, output digest and completeness of the generation stay three things: the index offers an action only if its output is there.
2. **One merge commit per build**: chunk lists, only what is missing is sent, every new output is read back and compared with its ID, one generation. Parallel builds lose nothing. Trim by last use, never an output in use; `-keep`, `-gen` (pinned, read-only).
3. **A generation is a GOCACHE** in the go command's own layout. Exported or mounted it needs no ZeroS3; an existing directory can be imported.
4. **DEFLATE records are stored as they arrive**, from any native client, and leave as they are stored for clients on links under 200 Mbit/s.

No format, store feature or flag of an existing command changed.

## Held-out results (code/HOLDOUT.md, fixed before the data was fetched; raw/holdout.jsonl; one run per version)
Each job: `go vet ./...`, empty local cache. Wall s:

| set | none | tar.zst | object per entry | **gocache** |
|---|---|---|---|---|
| A caddy, 100 Mbit/s, 20 ms: v2.11.7, v2.11.8 | 79.0, 77.3 | 54.4, 76.0 | 93.7, 96.7 | **26.6, 39.1** |
| A caddy, 1 Gbit/s, 5 ms | 70.0, 76.0 | 23.5, 42.1 | 30.5, 45.8 | **19.6, 34.9** |
| B client_golang, empty cache, 100 Mbit/s | **25.1** | 28.6 | 31.8 | 27.2 |
| C this repository, one 8 MB package, 100 Mbit/s | 17.3 | 9.0 | 20.8 | **6.2** |

- A, both jobs: 83 MB sent, archives 461. Store 276 MB, archives 629, objects 1069.
- All bounds of the plan were met. Output of `go vet` was equal in every arm.

**Costs.**
- **Settled size is worse.** After an offline `repack -apply` the per-object store is 190 MB, this one 271 (+42%): records that came as DEFLATE are not coded again. Development: 88 against 69 MB,
  for 83 CPU-s of repack saved. `-wire-link-mbit 0` sends raw and gets the smaller store. This also holds for `replicate` and `transfer` with `-wire-link-mbit`.
- It downloads more than a build needs: 750 MB of content in A against 486-612 for one object per entry, because results of changed packages are fetched ahead too.
- The first build pays 8% (B). Server CPU 8-12 s per job in A, archives 3-6.

## Tried and not kept
Fetching ahead only near the place in the job's order that the build has reached: at best 16% fewer bytes (2 MB window), waiting doubled, wall time level.

## Limits
- One host, a modeled link, single runs per version. The go command only; no Bazel, no OCI registry. A trusted writer can publish a wrong result under an action: only bytes are proven.
- Without `-keep` every generation stays. A commit reads the whole map of the tree.
- Tests: raw/tests.txt. Planted defects: raw/defects.txt.

## Integration of DF172, DF173 and DF174
All three were READY on the common pin with released leases; merged heads fd8e63f5, f415913d and 0cd682f5. Each keeps its own report; nothing was dropped.
- **Allocations.** DF172: section 16ze, command `dataset`, compose version 2. DF173: 4b6, pack codec 15, feature `packtable`. DF174: 16d2, DEFLATE unit codec 5, feature `dflexact`. DF175: 16zf (was 16ze),
  command `gocache`, `/_zeros3/v1/gocache`, header `X-Zeros3-Wire-Mbit`. No number was taken twice.
- **The one real conflict:** DF173 and DF174 both extended the store's list of known features. Either side alone would have made the engine refuse its own stores after a restart. The union is
  in, and the fixture reopens a store that has both.
- **Table records changed two expectations** (found by the first `fast`, both on DF173's branch alone): a test helper for packs of DEFLATE only did not switch them off, and one object that DF136 kept as edits is now
  cheaper as an ordinary one (159 700 bytes, before 327 136; as edits 146 221, less than the tenth they must save). The server's choice is right, so the engine stayed; `TestDF175TablesBesideEdits` holds it.
- DF173's section was missing in the source of the source map; added.
- **Records as they arrive, and tables.** A CSV that arrives as DEFLATE becomes a table record at the next `repack -recompress`, not by itself. That does not close the gap in settled size above (development: 92 MB,
  90 after a repack, 88 with `-recompress`; sent raw 63): it comes from references across records, which `-recompress` does not price.

`zeros3_df175_group_test.go`: one served store with releases as gzip and ZIP, CSV, logs, a Parquet file and a view of it made by the server; two builds at once turn them into artifacts of one cache. The store is optimized, recompressed
and reopened (58 table records, 5 recipes that name their compressor); another machine takes every artifact from a pinned generation over a compressed link; the sources are deleted and reclaimed; the cache is
exact as exported files and on a second server after the first store is closed.

## Gates (raw/gate.txt)
Commit 65e5e39e, engine f08b0fa8; the commit after it holds only this report.
- `scripts/validate.sh fast`: the first start failed with 2 of 2875 (above). After the fixtures were corrected: exit 0, 304 s; 2583 pass, 292 skip, 0 fail.
- **`scripts/validate.sh authority`, started once: exit 0, 1750 s**; 3227 selected, 2945 pass, 282 skip, and natively 125 selected, 114 pass, 11 skip; 0 failing, 0 unexpected skips. A clean run.
  It took longer than DF171's 1030 s; tests that sync much were slow on this host, on the pin too.
- Measured costs of the group's 46 new names were added: 305 of 3352 (9.1%) have none; the limit is 10%. Not run: race lanes beyond the named tests, root-qualify, qualify.
