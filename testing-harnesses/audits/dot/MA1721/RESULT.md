# MA1721 | Reuse authority record metadata within one immutable probe family

Stock DF77/78 B5 archive fixture, physically repacked with restartable blocks. Every probe keeps its own body/byte caches as before; only the already-parsed authority records are reused (top record only or the entire preloaded family). All 21 native runs had exactly the same requested digests in order, layout order, current/planned estimates, and reconstructed bytes.

Seven alternating rounds, 64 real probes per observation:

| Metadata lookup | Elapsed | Allocated bytes | Allocation calls |
|---|---:|---:|---:|
| Fresh | 9.46 ms | 6,398,736 | 13,084 |
| Top only | 8.85 ms | 6,215,968 | 11,292 |
| Family | 8.22 ms | 5,777,120 | 8,798 |

This is a test-only observation in a sealed unchanged store. It neither changes the codec nor memoizes verification across requests. An integration must separate exclusive/offline estimation from online mutation/reload or prove record identity stays fixed. The result is not a general read throughput gain; repeat on real release histories first.
