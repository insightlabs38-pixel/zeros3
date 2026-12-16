# F45 state

Status: active
Owner token: d81c28edf7b29e654d26b788f2cd5a77
Lease: expires 2026-12-16T11:13:19Z (renewed every <=40 min)
Branch: audit/f45-scientific-array-storage, directory testing-harnesses/audits/F45 only. Branch base 71678f1da (audit base used by F31-F44).
Engine pin: research/next 19eb389ce10e6dc48ac7e71e9ba50af748287a9d (DF114_COMPLETE; tested tree 903ddc9d7, validate.sh fast PASS and
authority (non-race) PASS incl. native lane, receipt DF114/raw/qualification.txt; closing commit changes only DF114 STATE/receipt).
Latest fully qualified published research/next at claim; planning anchor aad58753e and F44 pin 748c359bb are its ancestors.
Predecessor: F44_COMPLETE close 7d171affa (results 52144cf13, freeze 5290f9463), lease released 2026-12-16T10:10:50Z, renewer stopped,
only testing-harnesses/audits/F44/ changed over 71678f1da, author/committer insightlabs38-pixel, no trailers; verified 2026-12-16T10:13:19Z.
Checkpoint: claimed. Next: cost map of repBuilder/sniffers/numeric/structured paths for HDF5/NetCDF/Zarr; literature; corpus.

## Remaining obligations
- A authentic corpus (dev + untouched held-out families, HDF5/NetCDF4 monolithic + Zarr small objects, histories), byte/cost map, access traces.
- B exact alternatives: CDC/delta/ZN7/byte-plane vs multidim prediction ceilings (fpzip/zfp lossless), container residuals, native candidate.
- C lifecycle: ingest, range/whole reads, maintenance, reopen, prune/delete, transfer, deep verify, malformed/unsupported cases, Zarr snapshot.
- Freeze hypotheses/held-out before scored runs; focused tests; README/IDEAS; close.
