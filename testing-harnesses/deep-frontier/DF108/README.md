# DF108: structural container representations and exact component reuse

**Baseline** research/next 4064266c (DF106/DF107 integrated). Host 4 vCPU, Go 1.27.0. Branch research/df108; DF109
integrates. Oracle: every read compared byte for byte with the original file; every store `verify -deep` clean.

## Verdict
On authentic nearby histories the serving default (and `strong`) never selects a tar, Git or CAR representation:
deltas store N versions for about the price of one with fewer records. Structural cost is dominated by component
granularity (one record per member or packed entry) and per-version metadata, not by changed bytes.
`TestDF108Opts` dumps every option (raw/opts):

| family (4 versions unless noted) | CDC | delta plan (selected) | all-rep union | rep records, whole read (newest) |
|---|---|---|---|---|
| d-gitpack (jq 1.7.1-1.8.2 packs) | 13.8 MB | 7.62 MB | 12.26 MB | 11,374; 3.9 s modeled vs 38 ms CDC |
| h-gitpack (ripgrep 14.0.0-14.1.1, held out) | 9.34 MB | 5.15 MB | 10.03 MB | ~11.9k |
| d-packparam (jq 1.8.2, 4 pack parameter sets) | 51.3 MB | 47.1 MB | 52.7 MB | same objects, no shared stored bytes |
| d-gitar (jq `git archive` tars) | 3.99 MB | 1.65 MB | 3.34 MB | 864 (one per header, one per body) |
| d-sdist (setuptools 75.1-75.4 sdists) | 5.49 MB | 1.60 MB | 3.32 MB | |
| d-car (specs.ipfs.tech DAG: original, reordered, duplicated blocks; 3 sub-DAG CARs) | 3.82 MB | 1.65 MB | 1.71 MB | 203; whole 76 ms vs 19 ms |

* Git: one 7.7 MB pack as a representation prices 9.7 MB: 96 B of pack record per entry, plus a per-version object
  index (N x 52 B) and entry table (~40 B/entry) that differ every version, ~1 MB/version for 11k objects.
* Stored-byte identity is the only identity the Git and tar kinds share: d-packparam (same object ids, different
  delta/zlib choices) shares nothing. Logical reuse would need plaintext plus exact DEFLATE replay (ModeP, decoder only).
* CAR is the closest case: block components survive reordering, duplicates and sub-DAG roots exactly (union 1.71 MB
  vs 1.65 MB delta), but whole reads cost 4x.
* Ranged reads of a top-level Concat representation are sparse (4 KiB ~0.3 ms vs 11 ms whole, TestDF108ForceRep).
  Forced representations are replaced by deltas at the next default or strong pass.

## Retained: Git zlib inflater reuse (candidate a0117097)
Git analysis allocated a decompressor (window, tables) and a 32 KiB copy buffer per packed entry, twice per pack
(parse, resolve). The pooled `repGTzreader` now keeps both and resets them per stream. Output identical.
* Parse+resolve, GOMAXPROCS=1 (raw/ab-gitparse.txt): jq 490-590 -> 355-395 ms, ripgrep 385-455 -> 275-300 ms
  (-27 to -35%); allocation 1,057 -> 150 MiB (jq) and 121 MiB (rg) per pack; GC cycles 69-90 -> 10.
* Optimize stage, interleaved (raw/ab-optimize.txt): d-gitpack CPU 3.78-4.02 -> 3.05-3.21 s; held-out h-gitpack
  3.55-4.14 -> 2.92-3.11 s (-21%); plans, written and allocated bytes identical. The rep build is first-sight work:
  the plan cache serves later passes (0.28 s).
* `TestDF108GitInflaterReuse`: a reader whose previous stream failed (corrupt, truncated, size, Adler-32) decodes
  the next exactly; pack entries (extents, CRCs, ids) are identical after damaged parses.

## Measured boundaries (not changed)
* Pruning futile rep construction: no sound bound. A rep's bytes can be fully shared, so neither its read cost nor
  its per-version metadata proves it loses before it is built.
* `authRepBody.readSeek` has no Concat/CAR case, so a ranged read of a delta whose base is such a record would
  materialize the base. Neither the default, strong nor a scoped pass selected that shape (TestDF108ForceRep
  DF108_SHIFT), so it is latent; the fix is one case through `repRangeReader` plus read-model pricing.
* A second inflate of leaf full objects in Resolve (ids could be hashed during parse): about 10% of Resolve; not worth
  touching the ported parser while the kind is not selected.

## Interfaces and compatibility (for DF109)
No format, record, recipe or interface change. Private: `repGTzreader` gains `fr`/`copy`; `repGTadlerSink` and
`repGThashAdler` removed. Generated: Source map shifted (DF106 `code/tocshift.py`), `rgProducerSource` regenerated
(`ZEROS3_PRODUCER_UPDATE=1 go test -run '^TestDF45ProducerIdentity$' .`); regenerate both after any merge.

## Method
`code/build.sh FAM POLICY STAGES ARM` (PUT, optimize, online maintenance, compact, exact read-back, verify -deep);
policies default, norep (AllowRep off), nodelta, strong. `code/zeros3_df108lab_test.go.txt` (tag `df108lab`, copied
to the repository root): TestDF108Lab, TestDF108Opts, TestDF108ForceRep, TestDF108GitParse. Data: PyPI sdists
(gunzipped), `git archive`/`pack-objects` of jq and ripgrep, CARs from gateway.pinata.cloud (`code/carlib.py`
writes the reordered/duplicate envelopes). Running kubo locally to build CAR histories was not permitted.
