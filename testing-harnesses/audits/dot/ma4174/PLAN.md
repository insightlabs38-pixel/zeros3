# MA4174: use normalized CLR methods to steer ordinary exact delta matching

MA4158 rejects same-object pooling. Test a distinct use: normalized methods
locate earlier matching bodies, without creating a token lane or changing the
existing COPY/ADD format. Keep the native matcher unchanged outside
candidate intervals. Compare ordinary matching with eligible raw-body matches
and token-normalized matches; actually encode/decode full public adjacent
Newtonsoft.Json, System.Text.Json, and Microsoft.CodeAnalysis.Common DLLs.
Compare exact physical-file reconstructions and encoded bytes with an already
retained baseline, and separately account for the bytes of pinning the
otherwise-expired baseline. No execution, recompilation or patch deployment
of binaries. No claim of a production win if generic matching already finds
the relevant bytes.

Primary references: [ECMA-335](https://ecma-international.org/publications-and-standards/standards/ecma-335/)
defines metadata token and physical method layouts; tokens locate rows, not immutable cross-version IDs.
[Courgette's author notes](https://chromium.googlesource.com/chromium/src/%2B/38c3eb61c737a8d3313ca8cd31b0c514c9d35b05/courgette/description.md)
motivate removing relocation-like values for matching. Here normalized bodies are only lookup
keys: every emitted COPY points to equal bytes in the original older DLL.
[Understanding Differencing Algorithms for Mobile Application Updates](https://ieeexplore.ieee.org/abstract/document/10543054)
motivates judging encoder work and retention, not claiming a smaller program alone is faster.
The clipped generic arm separates interval partition costs from actual matching changes.
