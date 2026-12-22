# DF136: edited sources, deterministic data plus what was changed in it
Baseline research/next 6a8f1808 (DF132-DF135), engine 09f279f0. Candidate engine blob ce069789, frozen before the held-out run and unchanged since
(development tables predate its last fix, in the record log, and a reply field).
Contributor 1 of DF136-DF139; DF139 integrates and qualifies. Host: 4 vCPU, 15 GiB, ext4, Go 1.27.5, NumPy 2.5.3. MB = 10^6 bytes.
**Outcome: adopted, explicit producer call only. No new persistent format, feature flag, codec or default behaviour.**

## What it is
`zeros3 source put|adopt -from RECIPE -file EDITED s3://B/K` stores a file that began as a DF133 source and was edited: gaps, corrections, cut or inserted rows,
an excerpt, a measured column between described ones, other last bits. The object becomes an ordinary windowed delta (`ZW3`/`ZW4`, depth 1) over the unedited stream.
That stream is a source record no object names. All versions, keys and buckets share it; gc takes it with the last delta over it.
- **The producer finds the edits**, in one pass over the file and its own generator, and sends the finished delta after the JSON (`source_version` 2, `edit_bytes`). Nothing else is uploaded.
- **The server searches nothing.** It bounds the delta (1 MiB frames, 64 MiB in all), proves the object's SHA-256 through the stored form, prices the object's own
  chunks in the same pass, then proves the source's SHA-256, and only then publishes source, delta, object. At most two declarations run at once.
- Not worth 10% and 4 KiB: stored as an upload (`ordinary`). Content that already has an optimized form keeps it (`held`): other deltas may rest on it at a fixed depth.

**The one algorithmic change** is a seed for the existing matcher (`dwDcoreWParams.Aligned`): each window starts on the source's own diagonal, stays on it, and takes any 4 equal
bytes there before a new place. Anchors cannot place a table's rows, and lose dense edits. bsdiff (Percival 2003) has the same two rules for executables.

## Against F42/F43 (12 MB objects, development; raw/screen.coder.txt, raw/dev.objects.tsv)
| edits | own chunks, compressed | generic matcher, today's coders: delta | as built: delta, source and record |
|---|---|---|---|
| 1% / 10% of values missing | 12.0 / 10.4 MB | 37 / 526 KB | **33 / 160 KB** |
| float32 field clipped (10%) | 10.1 MB | 992 KB | **426 KB** |
| grid whose compiler fused the multiply-add | 8.6 MB | 199 KB | **80 KB** |
| rows: 4 described columns, 1 measured | 2.3 MB | 994 KB | **813 KB** |
- F43's limit of about 1% scattered edits was its matcher, not the idea. Its encoder already had residual copies, but they extend a neighbouring copy, and a matcher that needs a
  12-byte match on an anchor finds none in dense edits. On the source's diagonal they carry the class F43 refused; DF135's static columns take up to a further 20%.
- F43's detached base, 10% rule and direct creation are kept. Its separate patch list, several bases per object (one recipe already holds many sources) and hot framing are not needed.

## Results (allocated bytes after gc, compact, repack; raw/*.arms.txt)
| | logical | uploads | + archive optimizer | baseline's best route* | edited | edited + optimizer |
|---|---|---|---|---|---|---|
| development, 20 objects | 253.8 MB | 173.6 | 134.8 | 10.5 + 7.0 plan cache | **8.9** (6.0 is one opaque half) | 8.6 + 4.3 |
| **held-out, 13 objects** | 115.2 MB | 58.2 | 52.5 | 4.8 + 3.8 | **1.33** | 1.33 + 2.5 |
| 1 GiB field, 1% missing, a cut | 1073.7 MB | 1075.4 | - | - | **4.0** | - |
| controls (dev / held-out) | 130.2 / 62.6 MB | 69.9 / 26.7 | 48.7 / 26.7 | - | 69.9 / 26.7 | 48.7 / 26.7 |

*The unedited stream declared as an object, every version uploaded, archive optimizer. It works today, but stages all bytes, and its matcher does not know the diagonal.
- CPU, held-out: uploads 0.6 s; route 26.6 s; edited 1.3 s server + 6.8 s producer. 12 MB cost the producer 0.08 s (sparse) to 0.7 s (dense) of wall time.
- 1 GiB: producer 10.1 s, 14.7 s CPU, 117 MB RSS, 2.8 MB sent; server 8.0 s CPU against 5.5 for the upload, 47 MB RSS.
- The optimizer keeps edited objects in both profiles and shares ordinary data between versions (development set, serving profile: 8.64 to 8.23 MB planned, five history versions re-based).
- Controls: opaque bytes with the same edits, wrong seed, shuffled, xored, compressed: declined, stored exactly as by the baseline.

Reads over HTTP, new/chunks, geometric mean of medians (A/A 0.86-1.01; raw/*.reads.tsv):

| | dev, seekable (19) | dev, MT19937 (1) | held-out, seekable (8) | held-out, MT19937 (5) |
|---|---|---|---|---|
| 4 KiB range | **0.79** | 2.03 | **0.82** | 1.96 |
| 1 MiB range | 0.98 | 1.56 | 0.91 | 1.69 |
| whole | 1.25 | 2.39 | 1.12 | 1.88 |

- **Whole reads cost 1.5x (dev) and 1.8x (held-out) the CPU.** Half is SHA-256, taken per frame and per object: frames prove their own bytes, which a bare source cannot. 1 GiB whole: 3.1 s against 1.4 s, CPU 2.6x.
- Held-out at 4 clients: 4 KiB requests per second **-25%**, whole objects -28 to -33%; development +26 to +30%, and -20 to -14%. Peak RSS is lower throughout.
- **Useful** where storage or transfer matters and reads are ranges or occasional. **Unsuitable** for hot whole-object reads and for range serving from MT19937.

## Life cycle (raw/*.lifecycle.txt, zeros3_df136_test.go)
Closure replication moves 1.34 MB for 97 MB, which F43 could only model; to a build without `source1`, by chunks or in a bundle the bytes travel. Managed backup and restore keep the form.
The baseline build reads and verifies an edited store; 7d140c33 refuses it at open. Tests: overwrite, delete, prune, siblings, optimizer, revert, six crash points,
damaged and foreign deltas, races with deletion and maintenance.

## Defect found and fixed outside the mission
`agActive` read the record log's last group number without its lock. While a reader reloaded the index, or after a reload failed, the number is 0, and the next append
created group 1 **over the existing file of group 1**, losing its records. Shown on the baseline by TestDF136AppendDuringReload; it now takes one locked look and refuses an unread log.

## Limits
- Serves only producers that describe their data; how much real data that covers is unmeasured. All described fixtures are generated, on one host.
- Adopting after the optimizer has run answers `held` and saves nothing. Declare first, or use the baseline route above.
- A declined or failed declaration leaves its staged pieces for gc (17 MB on the held-out controls). A declined file was sent as a delta of about its own size.
- By the pricing rule an edited object needs about 6 KB to pay; the smallest one measured was 16 KB. Bundles and revert expand.
- The producer needs file and generator together; a changed recipe (other segments, other seeds) is another source.

## For DF139 (and DF137, DF138)
- Nothing reserved: no kind, codec, envelope version or feature. `source_version` 2 and `declared_source: 2`; version 1 requests are unchanged.
- `declareSource` is split into `srcRecipe.build`, `srcBuilt.stage`, `publishSource`; `proveInto(rec, pins, sink)` proves a record over unpublished bases while its bytes feed any sink:
  usable by any mechanism that publishes a base and a dependent together. Publish the dependent only if its content has no record, or keep its depth.
- `dwDcoreWEncode` with `Aligned` false is byte-identical. The planner does not use the seed (IDEAS.md). The producer sums changed, so plan caches are rebuilt once.
- Regenerated here, again on the combined tree: source map, producer sums.

## Tests and commands
404 neighbouring tests (raw/suites.txt): normal 383 pass, 21 skip; retire-all 273 pass, 10 skip, 0 fail, beside the 49 native-only `TestAuthority*` tests that fail the same way
on the baseline in that mode. Race clean. No blanket gate was run.
`devset.py|heldset.py OUT`, TestDF136LabDescribe, `split.sh OUT`, then `arms.sh`, `reads.sh` + `sum.py`, `lifecycle.sh`, `big.sh` with `S=<dir with bin/ and DF133's bench/>`. Read: Percival's bsdiff paper,
RFC 3284 section 3 (copy/add programs), F42, F43 and DF133 reports and code. The perf-book was not consulted again; DF133's notes on it were used.
