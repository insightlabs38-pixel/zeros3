# MA75: late-file numeric directory navigation at real model scale

Owner DF211 engine blob `13e90f420eedb4c0e3563f9919cbaf2fcf467ae9`. Status: research characterization, no accepted native patch.

The native ZN7 `ncNumcoreObject.ReadRange` scans from tensor zero to determine a cumulative gap-stream offset before decoding a selected range. The existing payload restart directory addresses encoded window payload positions, not original-file tensor positions. Opening already validates ordered nonoverlapping tensor spans. An immutable sparse anchor of (tensor ordinal, previous original-file end, cumulative gap prefix) every 64 tensors could avoid most irrelevant metadata iteration without changing the wire format. Dense prefix sums and binary search are alternative candidates; compare actual open cost and memory, range latency, gap-only and crossing reads, zero-length tensors, tail gaps, full sequential reconstruction and resolver/worker behavior before admission.

## Evidence

- Three existing local complete safetensors bodies (hashes and exact geometry in screen.jsonl): BERT 100 tensors, T5 110, Llama 23. The late-range issue is distribution dependent.
- Public model index JSONs, not model payloads: Qwen3-30B-A3B has 18,867 tensors across 16 shards (max 1,262), Qwen3-235B-A22B 36,945 across 118 (max 317), DeepSeek-V3 91,991 across 163 (max 588), Qwen2.5-7B 339 across four (max 97). Actual metadata bytes, index hashes and available revision identities recorded separately. Model names, shard counts and weights are metadata, not ingested native files.
- The exact pinned Qwen3-30B-A3B shard header was read using two HTTP 206 ranges only (8-byte prefix and 155,784-byte JSON header, no weight bytes). It contains 1,262 ordered tensor intervals in 3,999,975,056 bytes, with 155,792 total gap bytes (the header). Across 4,096 deterministic byte-offset queries, the current prefix walk would skip mean 627.31 tensors, p95 1,192; stride-64 anchors require 20 entries (480 bytes at three 64-bit values) and leave mean 31.07 skipped. Header SHA and computed distribution are in header-screen.json. These are geometric operation counts, not latency or native throughput.
- A large real model shard is not available for native replay here; a bounded native fixture preserving the observed skew and gap geometry, alongside the three complete real local files, is a sensible next gate. Do not claim that ZN7 supports every dtype/operator in every model.

## Primary sources and reproduction

- Safetensors format: https://github.com/huggingface/safetensors
- https://huggingface.co/Qwen/Qwen3-30B-A3B/raw/main/model.safetensors.index.json
- https://huggingface.co/deepseek-ai/DeepSeek-V3/resolve/e815299b0bcbac849fa540c768ef21845365c9eb/model.safetensors.index.json
- https://huggingface.co/Qwen/Qwen3-235B-A22B/resolve/8efa61729e24bd65b1d152b5ab5409052aa80e65/model.safetensors.index.json
- https://huggingface.co/Qwen/Qwen2.5-7B/resolve/d149729398750b98c0af14eb82c78cfe92750796/model.safetensors.index.json

Pinned shard: https://huggingface.co/Qwen/Qwen3-30B-A3B/resolve/ad44e777bcd18fa416d9da3bd8f70d33ebb85d39/model-00004-of-00016.safetensors . Range bytes 0–7 yields little-endian 155784; range 8–155791 gives exactly the header, total file length 3999975056. Use strict maximum download lengths and verify HTTP 206 and Content-Range (never fetch the shard as a whole). Then run header-screen.py with the header and total file length. The local screen.py reads complete pinned small bodies and validates sorted spans. Public metadata itself is not republished.
