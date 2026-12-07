# Reconstruct the selected DF49 audit overlay

Official source: closed `a43758fb9a605e0da132f2e5d9fc9589ea12a7dc`, SHA-256 `125c8761766169172da147656111cc47c64c3e6259f72a2c33b3267d2d2d8f5f`. Combined audit R2 SHA-256 `a3412374df18b4fb4f17682af6703546f53808e20981d2ed822459df71530302`. See [MA449](MA449/README.md).

1. In isolated scratch, retrieve those exact DF49 bytes and the closed DF48 source (read-only). Build the exact MA443 DF48 overlay using [the existing DF48 reproduction chain](RECENT_DF48.md).
2. Run `python3 MA449/code/port_df49.py /path/df49.go /path/df48.go /path/df48-ma443.go /tmp/df49-dot.go --gofmt /path/to/pinned-go/bin/gofmt`. The script refuses other input hashes and any other resulting bytes.
3. Use an isolated native DF49 test tree, copy the rebuilt output as that scratch tree's `zeros3.go`, apply `MA449/patches/test-adapter.patch` and add the exact MA449 test file. Add MA341's and MA428's existing audit sources for the named targeted gates. See focused/race logs for names. The root files on any actual branch are not part of this operation.
4. Read `MA449/evidence/` and the SHA manifest before adding newer candidate diffs. [DF48 journal](indexes/DF48_JOURNAL.tsv) still contains all earlier provenance.

Current known boundary: raw DF49's graph remains inactive for authoritative/representation-root stores, and DF50 work is read-only here.

## Selected overlays after MA449

Apply [MA451 inner.patch](MA451/patches/inner.patch) to the MA449 output in the scratch tree. Verify the new SHA-256 `65be1c2999e2aca494b4ae396ad19ea10fe0f4974e4ec3e404e5b0b166e2f249`. The exact sequence is [DF49_CHAIN.tsv](reproduce/DF49_CHAIN.tsv). MA445's existing-policy candidate remains available independently; the independently qualified graph sizing port is below. Do not apply both MA451 alternatives.

Apply [MA450 v2-forward.patch](MA450/patches/v2-forward.patch) after MA451 to add the guarded graph capacity hint, checking SHA-256 5c28820eead7f5248225849c8c23af1a99b3262227c8e6d57614d5a0252d08ac. [Forward qualification](MA450/FORWARD.md) records the tested layered source; neither clamped v1 nor insert-only growth is included.

Then apply [MA455 value reader](MA455/ma455-value-reader.patch), SHA-256 664de22789df06fefbebcf2bb0eaa4129bbc98666e44ddf3ad4a7a7dd4ce551a, and [MA459 immutable predefined tables](MA459/ma459-immutable-predefined-fse.patch), SHA-256 b69f4b28f3f65c24bbdd57bcf3172a4c8eba51524bdcf98271c42257f847a60e. [Native qualification](MA459/SELECTED.md) binds selection to that exact source. This does not add the buffered Huffman, periodic copy, compact inverse, or other independent candidates.

Next apply [MA460's verification-reader reuse](MA460/ma460-reuse-model-reader.patch), yielding SHA-256 f7457e63858b14944bea2dc6f0009405c4c3f916b2a15fd878e0ab8d0acaa620. The composition continues to decode exactly the same emitted verification record. See [native qualification](MA460/SELECTED.md). This does not apply the separate MA457 match-prefix candidate yet.

Apply only [MA457's four-byte match prefix gate](MA457/ma457-prefix.patch), SHA-256 d5b45e65c5db044a7a024a3bda898152311483945aa7674e0f1a837054070871. [Native qualification](MA457/SELECTED.md) combines the unchanged Zstandard model/checkpoint bytes, original compressed replay, and actual stored sparse/whole reconstruction. Do not apply the XOR longest-match experiment.

Apply [MA463's bounded model-history patch](MA463/ma463-span-bounded-prev.patch) to the qualified prefix build. Result SHA-256 0d69ece0beb2c0d2e8d69f45fa8becda518a4a2629606f4eb250e052e66840c0. It includes MA461's bounded initialization, so do not apply that patch too. See [forward verification](MA463/SELECTED.md). The alternate FSE tables and backward state scan are not included.

Apply [MA466's inferred Parquet dictionary map reuse](MA466/ma466-reuse-parquet-dict-index.patch) on the bounded Zstandard build. Result SHA-256 de3969ade65d8f0078831c3d54578b039af57363a6c0d5c30521f93d4e2e10c8. See [native selection](MA466/SELECTED.md). Apply the narrow page assembly below. The wider final-page, scratch-buffer, bit-unpack and metadata-cache candidates remain out of this chain.

Apply only [MA465 raw-only final assembly](MA465/ma465-raw-only-page-finish.patch). The exact overlay SHA-256 is `4933718c3f6f808dfe9ee8b515bc6a6aca34ab7debba6897d42fed76c483d131`; see [qualification](MA465/SELECTED.md). Do not apply the broader MA465 or MA470 variants.

Apply the independent [MA474 wide recipe column reservation](MA474/ma474-parquet-presize-column-metadata.patch). SHA-256 `0b883fbdf38b60e9d0c49a673e9d303e61026d74556301138a97e7655cb75ab6`; see [native qualification](MA474/SELECTED.md). No metadata cache is part of this overlay.
