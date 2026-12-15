# LR964: held-out BF16 tensor slices, actual independent pack control

Three pinned public Safetensors families ([Qwen3](https://huggingface.co/Qwen/Qwen3-0.6B/blob/e6de91484c29aa9480d55605af694f39b081c455/model.safetensors),
[SmolLM2](https://huggingface.co/HuggingFaceTB/SmolLM2-135M/blob/93efa2f097d58c2a74874c7e644dbc9b0cee75a2/model.safetensors)
and [OLMo2](https://huggingface.co/allenai/OLMo-2-0425-1B-Instruct/blob/48d788eca847d4d7548f375ad03d3c9312f6139e/model.safetensors)).
Nine immutable 512 KiB BF16 slices plus a uniform control.
The exponent-only arm won all nine comparisons at each window
width. Normal and race returned the same packed and touched byte
counts, complete byte equality and 61 guarded scattered 4 KiB
reads per specimen/window. Uniform kept the incumbent.

| Window | Independent pack → exponent split | Reduction | Coded bytes touched, split |
|---:|---:|---:|---:|
| 4 KiB | 3.807 → 3.216 MB | 15.53% | 3.065 MB |
| 32 KiB | 3.729 → 3.177 MB | 14.80% | 13.500 MB |
| 256 KiB | 3.723 → 3.173 MB | 14.77% | 96.779 MB |

Each arm pays identical window offset/digest/class and its own
encoding framing. Further tail coding did not beat raw tail in
these samples. Generic byte lanes closed most of the gap: 3.255 MB
at 4 KiB, just 1.19% above exponent-only. This is not a full-model
saving, physical allocation, or a production serving gain. The
existing kind-8 model path already reorganizes byte planes, so
MA4026 measures it natively after reclaim before considering any
new format or claiming a benefit over the actual serving baseline.
