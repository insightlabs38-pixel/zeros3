# DF198: container images, a registry whose layers are stored as files

Baseline research/next 4493ff8d (DF192-DF195, engine e687561e). Contributor slot 3; DF199 integrates, qualifies and publishes. MB = 10^6 bytes.
Host: 4 vCPU, 15 GiB, ext4, Go 1.27.5, docker 29.10. "Atlas" is in no branch; F56, F52, DF107, 108, 150, 163, 172-178 and the current source were used, perf-book was not consulted.
**Outcome: `zeros3 oci` is a registry for docker, containerd and others over one file tree. The next release of an image costs the link 5-55% of what a registry of blobs sends (one of eight: 84%), a store of three or four releases
is 12-36% smaller although the newest release is kept twice, and every digest still returns the publisher's bytes. The price is about half a CPU second per MB pushed, in the background, and 5-23 CPU seconds
on the host for each pull of an older release under its original digest.** No store format, feature or root kind is new; the pin opens and verifies the stores.

## The gap (raw/lab.txt, raw/other.txt)
| direction | on the pin | what is left |
|---|---|---|
| **container images** | the engine knows none; blobs of a rebuilt layer share nothing: each release adds all of its 45-79 MB | its files add 10-18 MB, the recipe for the exact blob 0.04 MB |
| versioned tables and arrays (Delta, Icechunk) | their own libraries work on S3 objects; an Icechunk patch adds 0.3 MB | a Delta update rewrites its file: 17 MB, the format's own choice |
| HTTP caches of Bazel, Gradle, ccache | objects; DF175's form for the go command | a front end, no new storage |

Found on the way: **on the pin every update or delete of a Delta table fails**, because ListObjectsV2 ignores `start-after`. DF196 has the repair (checked with its a47b3b17); it is not repeated here.
F56 kept the blobs and served decoded views of them, which saved nothing at rest; here the content is what is stored and the blob is what follows.

## What was built (zeros3.go, section 16zt)
1. **The tree is an OCI layout.** Layers lie in it as uncompressed tar files under their DiffIDs, cut where their files are: large ones alone, small ones in groups that end by content, headers apart. That
   sends 22% (dotnet) and 40-55% (python) less than ordinary chunks of the same tar file.
2. **The exact blob from a recipe** (DF174's units): 0.05-0.17% of what Go and zlib wrote, 5.5-6.4% of two others. It is used only after the blob was rebuilt with it once, and every answer is compared with its digest before the last bytes leave.
3. **`oci serve`**, the distribution API: pushes end when the blobs are stored as they came; conversion follows, one atomic generation a layer, and resumes from what the tree says. The newest release keeps its blobs too (`-raw-releases`).
   On the pulling host it keeps chunks it has seen.
4. **`plain/NAME`**: derived manifests with uncompressed layers and the same image ID, never under the original's name.
5. `oci push`, `pull`, `ls`, `cat` (one file: 0.4 MB and 0.6 s out of a 79 MB image), `verify`, `rm`, `prune`, `settle`.

## Held out (code/HOLDOUT.md, fixed before the fetch; raw/life.txt, raw/settled.txt). Against CNCF distribution v3 keeping its blobs in the pin over S3
| last two releases, docker holds the one before | link MB: blobs, **plain** | s at 100 Mbit/s, 20 ms: blobs, **plain**, exact | s at 1 Gbit/s |
|---|---|---|---|
| node 22 slim | 78, **36, 33** | 9.2, **5.6, 5.7**, 10.0, 9.7 | 4.6, **3.8, 3.1**, 9.3, 4.7 |
| Azure Linux base | 33, **3.1, 1.8** | 3.9, **1.2, 1.0**, 2.9, 2.6 | 1.4, **0.8, 0.8**, 2.4, 1.5 |
| ingress-nginx | 105, 108, **57, 91** | 12.3, 13.4, **7.5, 10.3**, 9.3, 11.5 | 5.4, 6.0, **4.4, 4.7**, 9.2, 6.2 |
| Keycloak | 235, **47, 39** | 21.1, 21.7, **6.5, 5.3**, 11.9, 11.3 | 6.8, **4.1, 3.6**, 12.2, 6.6 |
| unrelated: memcached, haproxy | 3.4, 15.0, **1.2, 15.3** | 0.5, 1.7, **0.3, 1.6**, 0.5, 1.7 | 0.2, 0.7, **0.2, 0.5**, 0.3, 0.7 |
| cold, first release of each set | 51-238, **54-239** | 4.0-21.3, **3.8-20.7**, 4.6-22.4 | - |

| store, MB: blobs, new | after online maintenance | repacked | `-raw-releases 0`, repacked | blobs, `optimize -canonical -archive` offline |
|---|---|---|---|---|
| node, 4 | 268, **219** | 265, 209 | 148 | **85** (605 CPU-s) |
| Azure Linux, 4 | 113, **72** | 110, 65 | 35 | 34 (215) |
| ingress-nginx, 3 | 323, **284** | 318, 277 | - | - |
| Keycloak, 3 | 712, **531** | 686, 474 | - | - |
| unrelated, 3 | 70, 76 | 70, 73 | - | 53 (114) |

- All digests and image IDs were the publishers'. `oci verify` rebuilt 66 blobs of the five stores, none bad; the pin's `verify -deep` is clean on each. An image built and pushed by docker runs after a pull from `plain/`; containerd pulls both forms.
- Pushes take as long as to the blob registry (0.06-1.4 s). Conversion: 0.25-0.74 CPU-s per MB, 3-31 s an image; the blob registry needs 0.02.

**Expectations.** Met: 1, 6, 7 for Go and zlib, pushes, stores of azl, ingress, Keycloak and mixed. **Missed:** node's store 0.82 (0.8) and link 0.46 and 0.43 (0.4); ingress v1.11.4 0.84 of the bytes (0.8: its Go programs
changed); cold `exact` pulls 1.24 (node), 1.17 (azl) and 1.29 (traefik) times the blobs' time (1.15); **`exact` pulls of a superseded release on the fast link take 1.5-2.0 times as long** (1.25);
conversion of memcached 0.74 CPU-s per MB (0.7).

## Limits
- **The offline archive form is smaller for programs that change a little** (node 85 against 148 MB): it stores deltas, and the optimizer does not look at files of trees. It needs the server stopped and helps no pull.
- Rebuilding makes 10-40 MB of blob a second on four cores, slowest for `gzip -9` (Debian's base). Where a signature or a pinned digest does not matter, `plain/` avoids it.
- Kept as they came: zstd layers, blobs under 16 KiB, streams whose recipe is over a tenth. No users or TLS; repositories share blobs. No referrers API. crane's `validate` does not know uncompressed layers.
- The measured engine is 31f9947b. Later changes are bounds on messages, a sortable time, and a defect that a test under load found: with one generation kept, a
  request could fail because another push had deleted the generation it was reading. raw/confirm.txt repeats one set on the final engine.
- One host, a modeled link, single runs; the store sizes are after one more idle maintenance pass than the runs waited for. No power loss.

## For DF199
- Taken: **section 16zt, route `/_zeros3/v1/images`, discovery `images`, command `oci`**, paths `zeros3/{layers,replay,kept}/` in a registry's tree. No store feature. Trees keep to DF150's rows (many extents of one chunk in a file).
- Changed elsewhere: `handleGocache` opens its generation through the new `fileTreeAt`, which closes the same race there. One case in `peerReplaySafe`.
- DF197 writes trees online in general; this route takes only files that name their SHA-256, 10^4 pieces a file in a few bytes each. Below an owner's prefix it is neither served nor announced.
- Regenerate source map and producer sums; srcmap.py has the row for 16zt. Tests and their times: raw/tests.txt; planted defects: raw/defects.txt. **No gate was run**, by assignment.
