# MA286: reuse one sparse copy buffer per backup or restore

**EFFECTIVE native backup capture.** The helper allocated a fresh 1 MiB slice for each file, even when most files held a few hundred bytes. The stopped-store capture and restore walks are serial: each now owns one lazily allocated scratch slice for the entire walk. No new pool, cross-request sharing, write ordering, or sparse-extent assumptions. Callers outside those two walks keep the original standalone interface.

| 192 files per native ext4 capture, six matched repeats | Heap before → after | Median new wall / stock A/A |
|---|---:|---:|
| Tiny dense (54,240 logical bytes) | 201.72 → 1.41 MB | .770× / .952× |
| Sparse (50.33 MB logical; 1.57 MB allocated) | 201.73 → 1.42 MB | .831× / 1.154× |
| Dense (151.05 MB logical) | 201.72 → 1.41 MB | .710× / .856× |

32-file controls saved 32.5 MB/capture; two-file controls saved ~1 MiB with wall close to A/A. Dense and sparse wall ratios are local setup measurements, not a restore claim. The long cases retained exact path, directory inventory, file bytes/SHA, and allocated ext4 blocks. Both the write/Sync/Close sequence and the post-copy promised digest are untouched. Managed backup/restore integration separately qualifies the production restore caller without attributing capture's measured speedup to restore. Capture was timed on the byte-identical sparse/capture functions before rebasing onto the revised inventory parser, which is not used by this capture benchmark.

Saved exact patch and reproducible harness. [Reproduction](REPRODUCE.md).
