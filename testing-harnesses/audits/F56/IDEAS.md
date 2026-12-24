# F56 ideas beyond this audit's scope

- **Compressed decoded responses.** A decoded view sends plaintext: 2.5x the bytes of the blob on dev-rt. Wire
  compression of the response (gzip -1 or the native wire codec of `replicate -wire-link-mbit`) would bring the
  incremental pull of dev-rt to about 0.51x of the blob pull (raw/*-incpull.jsonl, model column). That is DF163's
  transport question, not artifact identity, so it was measured as a model only.
- **Retention by lineage, online.** The canonical form pays only for superseded versions (whose compressed reads are
  rare); the newest layer of a family is pulled compressed and is best kept as chunks. An online policy that moves a
  layer to its canonical form when a newer layer of the same lineage arrives needs the B8 pass in online slices and a
  lineage from the OCI documents in the bucket (manifest -> layer, repository links): registry stores name blobs by
  digest (docker/registry/v2/blobs/sha256/..), so the slice's key families are one blob each.
- **Seek points that survive restarts.** 0002's points are a cache; a large cold layer pays one full decode after
  each restart before its first deep range. A sidecar record (like a SOCI ztoc, but owned by the store) would need a
  format feature and lifecycle; measured first-read costs (raw/*-pull.jsonl, index rows) say when it would pay.
- **zstd layers.** OCI tar+zstd layers get 415 from the view (c-zstd). The body form already covers zstd containers
  kept canonical; the inflate form needs a standard-library zstd decoder.
- **A lazy-pull consumer.** Decoded ranges plus the file index are what a lazy snapshotter needs without a separate
  index artifact or re-encoded layers. An integration (stargz/SOCI-style snapshotter backend) is a runtime project.
