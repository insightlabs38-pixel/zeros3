# DF109: actual Go 1.27 type-descriptor layout and reversible columns

Independent research on the current DF135 native normalization implementation. Three authentic historical ZeroS3 source revisions (f6020da0439d4ae0cfb017bd66b943afba88cefd, 410606201f1b97f87b007ecedd0cd6629031b185, 6a8f18084021014b79f5b379c56c77554baa746e) are built with the exact local Go 1.27 toolchain, same source filename, -trimpath -ldflags=-buildid=, no source edits. Source and produced binary hashes, toolchain and exact independent executable test are retained. No files are committed to owner branches.

## Actual toolchain finding

The newer Go 1.27 Linux amd64 builds do **not** have the older ELF .typelink organization used by many Go metadata analyzers. They contain a distinct .go.type section, and the runtime's compiled moduledata.typedesclen identifies an initial sequential descriptor area. This is not a different assumption about .rodata: the observed ELF metadata is genuinely different. The experiment checks the module's type start/end against actual ELF runtime type symbols, then uses descriptor kinds and sizes from this exact Go toolchain's internal/abi.Type.DescriptorSize and runtime.moduleTypelinks source to walk the descriptor area. It validates the discovered 64-bit type headers, name data and pointer-offset bounds, keeping other bytes unchanged. All 5,238 / 5,258 / 5,406 selected descriptors validate, with exact descriptor-area end and no refused entries. The log's historical label “typelinks” refers to that descriptor count, not a section present in these binaries. No generic layout claim for stripped, PE, other architectures, future ABI or non-Go executables.

The native executable normalization itself was reconstructed and byte-checked for each complete authentic binary before the new type-column studies. Apply two post-normalization variants to the exact type section only: in-place previous-value encoding of the two 32-bit type offset cells with charged explicit location/checkpoint metadata, and zeroing those cells with delta-coded separate values and explicit location metadata compressed as a sidecar. Both reverse to the exact incumbent normalized type-section bytes. Sidecar compression is counted in full. The test also uses the actual native XD encoder and exact frame decoder on consecutive normalized type sections. This is not a full binary delta improvement or a production-format/range proof.

## Actual results

| Source | Native compressed section | In-place + metadata | Zero-column + metadata |
|---|---:|---:|---:|
| f6020da0 | 468,751 | 471,505 | 466,279 |
| 41060620 | 469,401 | 472,068 | 466,791 |
| 6a8f1808 | 481,850 | 484,644 | 479,282 |

| Consecutive authentic pair | Native type-section delta | In-place + full sidecar | Zero-column + full sidecar |
|---|---:|---:|---:|
| f6020da0 → 41060620 | 317,660 | 319,721 | 313,543 |
| 41060620 → 6a8f1808 | 337,727 | 340,072 | 333,672 |

Exact current 34–35 MB binaries, not toy relocations. Zero-column saves about 4 KB per actual type-section delta (1.2–1.3% of that section's delta, not the complete binary); in-place variant loses after metadata. Single-arm elapsed values are incidental, no throughput claim. The type-section benefit does not warrant a new version of the entire native representation on these results alone. **Hold both format variants.** A follow-up could exploit the Go 1.27 contiguous descriptor layout to derive bounded descriptor positions rather than retaining the conservative explicit position map, or use actual descriptor identity alignment across release pairs; measure a wider binary family and exact selective range reconstruction before revisiting. Do not silently extend Go 1.27 layout assumptions to older or future builds.

Reproduce with the historical public source bytes copied into equal-named local source files and exact toolchain flags from the receipts, then ZEROS3_EXE71=/path/to/version-dirs go test -v -run '^TestBacklogExe71$' zeros3.go zeros3_backlog_exetype71_test.go on DF135. All measured results passed the independent exact decode checks. This is a source/experiment artifact only, not an engine-format or cumulative patch.
