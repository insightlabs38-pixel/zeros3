# MA85: Exact model replay and point ranges

Closed DF40 71441eebdf2d614abc7c912fd19a150460d65c1b, contiguous lines 122071–123105. Candidate composition is [selected-after-ma84.patch](patches/selected-after-ma84.patch): apply LR50 capped then MA84 selected first. No representation grammar, feature keys, budgets or storage selection changed.

| Retained | Evidence |
|---|---|
| Reuse stream and residual windows | On a real 1.18 MB GGUF byte source, per-stream allocation fell 2.38 MB→262 KB at width 1 and to 525 KB at width 2. Five paired median time ratios were 0.76 at widths 1 and 2. Kept the original plaintext and member SHA checks and the short-output error. |
| Fill range slices directly | A 49,153-byte, unaligned, derived width-2 range dropped 418,688→103,680 B/op and median paired time was 0.64×. At width 144, 613→32 allocations and 0.69×. This is a memory-backed engine-path benchmark, not a media throughput claim. Same member read counts/bytes and logical work charges. |
| Validate but do not materialize unneeded recipe metadata | A valid 14,000-op synthetic reachability recipe fell from 3,197,208 B/14,022 allocations to 48 B/1 allocation and 0.11× paired time. That's a stress test, not a typical model. Real named ranges still validate and compare exact output. |
| Avoid redundant layout work | GPT2, stories260K and BERT layout hashes stayed exact. The ONNX BERT test fell from 97 to 61 logical ReaderAt calls, a modest 680-byte difference. BERT's memory-backed CPU lane was 1.24×, so this is a call-count result, not an ONNX latency win. Legacy typed MNIST remains unsupported rather than being misclassified as raw tensor data. |

See [invariants](code/INVARIANTS.md), [paired benchmarks](raw/bench-summary.tsv), [source pin and artifact reproduction](code/run.sh). Source files, synthetic mutations and storage aren’t committed outside this audit directory. Exact range checks: 406 across seven widths, including copy, stored and derived base operations, unaligned boundaries and final chunks. No full suite claim.

Combined race and standalone build/vet passed. Nine actual native representations (three revisions each of BERT ONNX, GPT2 Safetensors, and stories260K GGUF) kept identical recipe and root digests; stock and selected both passed 12 matching signed whole/range reads after reopen and deep verify. The existing ONNX opt-in was enabled only in this test.
