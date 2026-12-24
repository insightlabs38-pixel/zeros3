# Held-out plan (committed before any of its data was fetched; the engine is frozen at the commit named in raw/holdout.txt)

Development used pythia-14m (with AdamW state from local steps) and 12 layers of SmolLM2-135M, layouts hf1, hf5, mp2, mp4, dcp:2, dcp:4, dcp:2x2, dcphf:4.

States, all public, inert Safetensors from Hugging Face:
| name | source | cut |
|---|---|---|
| qwen | Qwen/Qwen2.5-0.5B, bf16, width 896 | layers 0-4 and the norm, no embedding |
| neox | EleutherAI/pythia-160m, fp16, width 768 | whole |
| conv | timm/resnet50.a1_in1k, fp32, 4-axis tensors | whole |
| steps | EleutherAI/pythia-31m, steps 142000 and 143000 | whole; everything differs |
| noise | random bytes in the shapes of conv | - |

Layouts, none used before: mp8, dcp:3 (uneven), dcp:4x2 (a mesh of two axes), dcphf:3, hf4 (other order). If a source is not served, the nearest one of its kind is used and named.

1. qwen, neox, conv, noise: hf1,mp8,dcp3,dcp4x2,dcphf3,hf4 as six generations of one tree; code/lab.py, 3 rounds, with an offline repack at the end.
2. steps: 142000 as dcp3, 143000 as dcp3, 143000 as dcp4x2.

Expected, over the pin's `tree import` / `tree sync` on the same directories:
- a new layout of a stored state allocates at most 2% of its size (pin: 15-45%), its incremental bundle at most 2%;
- six layouts after repack take at most 3% more than one layout alone does after repack;
- saving takes at most 1.2 times the pin's CPU, a warm restore at most 1.5 times its wall time;
- on `steps`, the second generation costs what it costs the pin, within 1% of bytes and 10% of CPU;
- every restored file is byte-identical, `verify -deep` is clean.

## Second set (committed before it was generated)

The first set missed one bound: a warm restore that ends in 8 tensor parallel ranks took 1.71 times the pin's time (0.256 to 0.150 s), since every rank's
file read and proved the whole matrices again. `exportWoven` was added after that; the set above stays as measured on engine 5455714b.
qwen layers 10-14 (`qwen10`), unused so far, in the unused layouts mp6 and dcp:6 (896 columns do not divide by 6): hf1,mp6 and hf1,dcp6, 5 rounds each.
Expected: warm restore at most 1.25 times the pin's, and all bounds of the first set.
