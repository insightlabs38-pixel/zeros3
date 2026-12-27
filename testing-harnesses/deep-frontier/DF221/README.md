# DF221: action caches for Bazel, results that are offered only with every blob they name

Contributor slot 2 of DF220-DF223; DF223 integrates and runs the gates. Pin research/next eaaea2a8 (DF216-DF219, engine 333791bd). MB = 10^6 bytes.
Host: 4 vCPU, 15 GiB, ext4, Go 1.27.5, loopback. Clients: Bazel 2.1.0 (the newest Bazel this host could fetch: npm's @bazel package; GitHub and
releases.bazel.build are closed here) and bazel-remote 2.6.4 (built from proxy.golang.org). Specs read: REAPI v2 messages (the .proto as generated in
bazel-remote's module), bazel-remote's HTTP server and its AC validation, OCI's descriptor; DF175, DF196-DF199 and the current source.

## What was missing (cost map on the pin)
- DF175 serves the go command only: one output per action, no trees, its own client program. Nothing spoke a protocol that other build tools use;
  DF198 lists Bazel's HTTP cache as "objects" only. As objects (or in bazel-remote, or a disk cache) a result and its blobs live and die apart:
  bazel-remote takes a result whose blobs are missing and evicts blobs by LRU, then answers a miss; a disk cache or an S3 bucket has no rule at all.
- No store tells the client's two names apart: a blob's digest proves its bytes, an action key is a claim. A second, different result replaces the first.

## What was built (zeros3.go section 16zf2; PROTOCOL "Action cache endpoint", OPERATIONS "Action caches for Bazel", ARCHITECTURE, STATUS)
1. **A cache is a file tree**: `ac/xx/KEY` the ActionResult exactly as it was put, `cas/xx/HASH` the blob. A generation publishes a result only with its
   whole closure: output files, stdout, stderr, output directories as Tree blobs (or root Directory graphs) and every file in them, in the stated sizes.
   Lookups check it again. `verify` reads every blob and walks every result. No format, store feature or root kind is new.
2. **`/_zeros3/v1/actions`**: lookups with the closure's blobs described in the same answer; commits that merge into the head, so writers on many hosts
   never retry. Results are immutable: a later one with other outputs is kept out ("kept"); one that differs only in execution metadata is "same".
3. **`zeros3 actions serve`**: Bazel's HTTP protocol (`/ac/`, `/cas/`, GET/HEAD/PUT, any prefix). A blob is checked against its digest and answered when
   its chunks are on the server; a result when its generation is published; puts that wait share a commit. Reads leave only once proven (last 32 KiB held).
4. **Archives are cut at their members**, each member as it is cut alone, so a static library shares its chunks with its object files.
5. **Retention**: `-trim-days`, `-max-mib` by last use; blobs go with the last result that names them; a blob that no result named waits (Bazel puts
   blobs first). `-gen` pins a generation, `-readonly`, `-keep`. Shared with ociSet/ociVerify/ociClient (16zt): ociCut's ordering is now `ordered()`.

## Results: 3 interleaved rounds, medians (raw/rounds.jsonl, raw/rounds-summary.txt; code/bench.py; frozen engine 475529e5)
Wall s per step; every arm's outputs equal arm none's in all 216 builds, all usable (brotli round trip, 4 libuv tests, cmark rendering); hits equal.

| | none | disk cache | bazel-remote | **zeros3** |
|---|---|---|---|---|
| brotli 1.1 cold / warm | 8.26 / 9.59 | 8.04 / 0.32 | 9.58 / 0.50 | 9.99 / 0.58 |
| brotli 1.2 next / warm / comment / code | 11.1 / 9.8 / 10.4 / 9.6 | 9.8 / 0.32 / 10.1 / 0.66 | 10.1 / 0.51 / 11.4 / 0.79 | 10.1 / 0.60 / 9.6 / 0.80 |
| libuv 1.46 cold / warm | 8.36 / 8.00 | 8.59 / 0.44 | 9.46 / 0.84 | 10.59 / 0.98 |
| libuv 1.48 next / warm / comment / code | 8.7 / 8.7 / 8.6 / 8.2 | 9.2 / 0.46 / 9.2 / 6.1 | 10.2 / 0.78 / 10.1 / 6.5 | 10.2 / 0.97 / 9.8 / 6.5 |
| store MB after all steps (brotli, libuv), du | - | 13.2, 24.3 | 7.8, 14.0 | 8.0, 22.7 |
| ... in bytes, final engine; zeros3 after `gc`, `repack` | - | - | 5.12, 4.63 | 7.82, 23.13; **0.97, 2.41** |
| cache CPU s, all steps (brotli, libuv) | - | - | 1.20, 4.09 | 2.48, 7.10 |

- **Same outputs under other keys cost nothing**: a comment in a header that every file includes (71 and 247 new keys) sent the store 0-0.8% of what Bazel put.
  On cold builds it was sent 58% (brotli) and 85% (libuv) of the put bytes: libraries shared their members' chunks.
- **The price is a durable commit per result**: 2.4-3.7 ms each, one per action since Bazel 2.1 uploads one action at a time; cold builds 4-12% slower than
  bazel-remote (held out: 23%), warm ones 0.08-0.19 s slower; twice its CPU. As left (16 generations, no maintenance) libuv's store is 1.6 times bazel-remote's zstd store;
  after an offline `gc` and `repack` it is 0.52 (brotli 0.19, cmark 0.33) of it, and reads back whole (raw/settled.txt). Online maintenance was not measured.
- **Tried, not kept**: answering a blob put before its chunks leave (as DF175 does): no difference in two interleaved rounds of both projects (raw/ab-send-ahead.jsonl).

## Held out (code/HOLDOUT.md, committed in 61a3dd09 before the fetch): cmark-gfm 0.29.0.gfm.6 to .13
Every cmarkgfm release since 2023 carries the same sources, so the plan's pair did not exist; 2022.10.27 and 2025.10.22 were used (decided before any run).
Medians, bazel-remote / zeros3: cold 4.66 / 5.75, warm 0.42 / 0.53, next 5.25 / 5.23, warm 0.54 / 0.50, comment 4.82 / 5.29, code 0.49 / 0.48 s; store 4.78 / 5.89 MB (disk 9.84).
Met: 1 (outputs, rendering, hits), 2 (verify 3 of 3), 6 (0.7% sent). **Missed: 3, warm 1.26 times (bound 1.25; the second warm 0.93); 4, cold 1.23 (1.2);
5, store as left 1.23 times bazel-remote's (1.15)**, 0.60 of the disk cache's (met). Repacked it is 0.74 MB, 0.33 of bazel-remote's (not the planned measure).

## Interruption, reopen, prune (raw/life.txt, libuv)
- Server and front end killed 4 s into a cold build: Bazel finished with warnings; reopened, `verify` clean with 93 results; the next build hit exactly those 93.
- `trim -max-mib` to half: 212 results with what only they named went, verify clean, the next build hit the other 38 and put the rest back; an exported
  generation passed oracle.py's own check of names and closures; after a restart all 250 hit.
- **A real defect found here and fixed**: a front end that had described a blob skipped its put after another client trimmed it, so 204 results were refused
  (life2 in raw/life.txt, engine 475529e5). Now a put is skipped only for a blob still on its way; TestDF221AfterTrim fails on the old engine. The final engine
  differs from the measured one only there; one more round on it (raw/confirm.jsonl) gives the same picture.

## Independent proof
- `code/oracle.py`, a client written from the .proto and the HTTP description: scenarios against both caches (raw/oracle-protocol.jsonl). zeros3 refuses a result
  before its blobs (400) where bazel-remote takes it and answers miss; bazel-remote serves the later of two results, zeros3 the first; neither serves an incomplete one.
- Storms of 8 threads on two front ends of one cache, every hit's blobs read and compared (raw/storm.txt): 0 errors, verify clean. **The first storm found results of one
  action twice in a commit (503 for the whole commit)**; fixed, TestDF221SameKey.
- 9 focused tests and a fuzz target; 8 of 8 planted defects caught, one only after TestDF221Broken was added (raw/defects.txt). Runs: raw/tests.txt.

## OCI descriptors, compared
An OCI descriptor carries a digest and size (content) and a media type (a typed claim); manifests make a typed graph, and a tag is a mutable name. REAPI's Digest has
no type: a blob is a file, a Tree or a Directory by where a result names it, and the action key is like a tag, a claim. Here results are immutable and published only
with their graph, as a registry refuses a manifest whose blobs it lacks. Images and their graph stay with DF220, packages with DF222.

## Limits
- One host, loopback, Bazel 2.1 only (its HTTP client; newer Bazel's protocol is the same paths, not tested). No gRPC, no remote execution, SHA-256 only.
- A trusted writer can publish a wrong result. A front end may still give a blob it read before a trim, proven by its digest. Commits read only what they touch,
  but a trim walks every result. Kill tests are SIGKILL on one virtual disk; no power loss.

## For DF223
- Taken: section **16zf2**, route `/_zeros3/v1/actions`, discovery `actions` 1, command `zeros3 actions`, message magic `ZSAC0001`. No store feature or root version.
- Seams: `Store.actCommit`, `Store.actLookup`, `Store.actVerify`, `actClosure` (REAPI closures, usable for other result graphs), `actCut` and `ociCutter.ordered`.
- Regenerate source map lines and producer source (srcmap.py has the row); costs of the 9 new tests (under 1 s each) are in raw/tests.txt. **No gate was run**, by assignment.
