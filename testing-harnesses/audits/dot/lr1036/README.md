# LR1036: tensor alignment can eliminate the reason to retain a suffix

Primary reading: the official [Safetensors metadata format](https://huggingface.co/docs/safetensors/main/en/metadata_parsing)
makes tensor extents independently seekable from header offsets.
[ZipLLM (NSDI 2026)](https://www.usenix.org/system/files/nsdi26-wang-zirui.pdf)
uses whole-tensor deduplication and local delta structure, not a guarantee
about ZeroS3's signed range boundaries. The August 2026 preprint
[Brevis](https://arxiv.org/pdf/2608.02162) synthesizes reversible programs
and scores serialized size at write time; a self-contained tensor program
still does not establish bounded window decode. Any ZeroS3 planner trial
in that direction needs explicit per-window access, work limits, and holdout
storage/ingest/read costs. We did not import their throughput claims.

Conditional byte-geometry sweep on three complete, hash-pinned public
Safetensors and the two exact MA4254 reconstructed layouts. The model
uses the same 256 KiB response split then sweeps 32k–128k decoded elements
per window, varied byte widths, and deterministic drift versus tensor starts.
It is not actual model-loader traffic or proof that a window was cached.

At 64k elements and 512 KiB ranges, drift admits all 32 potential first
suffixes for the four sufficiently large files. Tensor-aligned starts
admit none for the three-tensor Pythia/OLMo fixtures or tested tiny Llama
starts, but 29/32 in the more densely cut tiny T5. In the drift panel,
the now-useless final pull conditionally clones another 3.96–4.22 MB
per 32 ranges. For 384 KiB BERT ranges the final pull is only 128 KiB,
so the existing minimum already avoids final clone bytes.

Select no format policy from this. MA4278 bounds retention explicitly
to the active top-level signed range. MA4268 measured first-write live
heap; the numbers here are potential cloned bytes, not measured heap.
If benchmarking a real model loader, record its HTTP traces before
choosing alignment and concurrency as representative.
