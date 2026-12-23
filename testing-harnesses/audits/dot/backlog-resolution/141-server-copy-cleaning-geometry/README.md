# 141: Real native pack range-copy economics

DF118/F36/DF125, held (new remote cleaning lifecycle). Exact owner `8c8941471b643db3f833a6246fb3f0795041c396`, engine blob `93e4d6b121baf1c85a95bea369802a5ec3e09c7c`. Use real CLDR/CRD corpus bytes, 256 unique 64KiB blocks, native v2 packs and actual native local S3 API backed by an isolated test store. Source and target native pack bytes/IDs verified. Source ETag used as a copy condition. Two contiguous ranges become nonfinal multipart parts and the exact destination index/footer is the final literal part. No remote registry changes, deletion, or proof shortcuts. Full destination readback and native pack verification occur in both arms.

| Actual operation | Literal client upload | Full verification readback |
|---|---:|---:|
| ordinary complete target | 12,596,048 B | 12,596,048 B |
| range-copy + final index/footer | 10,048 B | 12,596,048 B |

12,586,000 B copied, 99.92% reduction in client upload payload only. Source object 16,794,704 B. Target byte-identical and native ID identical. Local CPU ~127 vs 133 ms, wall ~85 vs 98 ms; don't claim performance speedup. Internal provider copy and old-object upload are not part of the quoted client upload figure.

Actual record-boundary geometry (bytes; no ideal fixed record assumptions):

| Survivor geometry | Target | Copyable |
|---|---:|---:|
| two long runs | 12,596,048 | 12,586,000 |
| leading dead, two runs | 12,596,048 | 6,292,992 |
| fragmented 75% | 12,596,048 | 0 |
| three long runs | 15,745,040 | 15,732,496 |
| tail-only layout | 8,397,392 | 0 |

S3 requires each nonfinal multipart part to be at least 5 MiB ([AWS limits](https://docs.aws.amazon.com/AmazonS3/latest/userguide/qfacts.html)); these are conservative actual contiguous range opportunities under that rule, not an optimal multipart segmentation solver. Geometry alone strongly gates relevance. Actual local copy success is not AWS/other provider qualification. Preserve old object and verified destination independence. Real remote cleaner would require authoritative lease and registry transition, independent verification, explicit provider capability, retry/recovery, cost accounting for readback and a safe no-copy fallback. Do not ship a default without those.

Reproduce: exact engine, code files here, Go 1.27; `ZEROS3_HISTORY125_BASE` points to the archived real CLDR/CRD concatenation matching source.sha256. `go test zeros3.go zeros3_backlog_heat93_test.go zeros3_backlog_copy141_test.go -run '^TestBacklogCopy141$' -v`. Initial broad invocation ran an unrelated helper test without its fixture root, while target passed; retained raw initial log. Focused target rerun passes.
