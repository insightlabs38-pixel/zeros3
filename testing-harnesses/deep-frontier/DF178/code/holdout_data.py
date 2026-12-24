"""Fetch and cut the held-out states: holdout_data.py OUT [2]   (2: the second set)"""
import sys, re, os
from concurrent.futures import ThreadPoolExecutor
from huggingface_hub import hf_hub_download
from safetensors.torch import load_file, save_file
out = sys.argv[1]; os.makedirs(out, exist_ok=True)
get = lambda a: hf_hub_download(a[0], "model.safetensors", revision=a[1], local_dir=f"{out}/dl/{a[2]}")
if len(sys.argv) < 3: q, c, a, b = ThreadPoolExecutor(4).map(get, [("Qwen/Qwen2.5-0.5B", None, "qwen"), ("timm/resnet50.a1_in1k", None, "conv"), ("EleutherAI/pythia-160m", "step142000", "neox"), ("EleutherAI/pythia-160m", "step143000", "neox2")])
save = lambda n, d: save_file({k: v.contiguous() for k, v in d.items()}, f"{out}/{n}.safetensors", {"format": "pt"})
if len(sys.argv) > 2:
    a, b = ThreadPoolExecutor(2).map(get, [("EleutherAI/pythia-70m", "step142000", "neox7"), ("EleutherAI/pythia-70m", "step143000", "neox72")]); a, b = load_file(a), load_file(b)
    save("qwen8", {k: v for k, v in load_file(f"{out}/dl/qwen/model.safetensors").items() if (m := re.search(r"layers\.(\d+)\.", k)) and 8 <= int(m[1]) < 16})
    save("neox7", a); save("neox72", b); save("tuned7", {k: b[k] if re.search(r"layers\.5\.", k) else v for k, v in a.items()}); sys.exit()
q = load_file(q); save("qwen", {k: v for k, v in q.items() if not (m := re.search(r"layers\.(\d+)\.", k)) or int(m[1]) < 8})
save("conv", load_file(c))
a, b = load_file(a), load_file(b); save("neox", a); save("neox2", b)
save("tuned", {k: b[k] if re.search(r"layers\.(10|11)\.", k) else v for k, v in a.items()})
for n in ("qwen", "conv", "neox", "neox2", "tuned"): d = load_file(f"{out}/{n}.safetensors"); print(n, len(d), sum(v.nbytes for v in d.values()) / 1e6)
print("differ a step apart:", sum(a[k].numel() for k in a if not a[k].equal(b[k])) / sum(v.numel() for v in a.values()))
