# MA1407: compare borrowed payload windows with sized proof buffers

Verify the same real pack bodies and entries using stock scratch, index-sized scratch (MA1405), or a borrowed buffered-reader window with sized-copy fallback. The borrowed bytes are consumed and validated before advancing the reader, consistent with [Go's Peek/Discard contract](https://pkg.go.dev/bufio#Reader.Peek). No check is omitted. All compared proofs returned the same IDs and entry lists.

| Fixture | Stock alloc / wall | Sized | Borrowed |
|---|---:|---:|---:|
| Small dense | 6.56 MB / 17.53 ms | 1.83 MB / 15.78 ms | 1.82 MB / 16.11 ms |
| Large coded | 4.85 MB / 68.64 ms | 3.82 MB / 67.23 ms | 3.67 MB / 66.20 ms |
| Large raw | 4.02 MB / 42.65 ms | 3.61 MB / 35.44 ms | 3.22 MB / 40.18 ms |

Borrowed buffers give only modest extra allocation savings after sizing and did not reliably improve time beyond the simpler sized implementation. They also add a lifetime branch for the validation callback and damaged-record walk. Keep that variant experimental; qualify the smaller index-sized scratch change.
