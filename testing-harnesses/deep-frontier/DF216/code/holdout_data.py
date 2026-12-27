"""Fetch and cut the held-out states (code/HOLDOUT.md): holdout_data.py OUT"""
import os, re, subprocess, sys, torch
from huggingface_hub import hf_hub_download, snapshot_download
from safetensors.torch import load_file
out = sys.argv[1]; os.makedirs(out, exist_ok=True)
q = load_file(hf_hub_download("Qwen/Qwen2.5-0.5B", "model.safetensors", local_dir=f"{out}/dl/qwen"))
q = {k: v.contiguous() for k, v in q.items() if not (m := re.search(r"layers\.(\d+)\.", k)) or int(m[1]) < 12}
torch.save({"model": q, "optim": {}}, f"{out}/h1.pt")
print("h1", len(q), sum(v.nbytes for v in q.values()) / 1e6)
src = snapshot_download("EleutherAI/pythia-70m", revision="step143000", local_dir=f"{out}/dl/pythia70m", allow_patterns=["*.json", "*.safetensors", "*.txt"])
subprocess.run([sys.executable, os.path.join(os.path.dirname(os.path.abspath(__file__)), "train.py"), src, f"{out}/h2", "1,2"], check=True)
for s in (1, 2):
    d = torch.load(f"{out}/h2/step-{s}.pt", weights_only=True); print("h2 step", s, len(d["model"]), len(d["optim"]), sum(v.nbytes for v in {**d["model"], **d["optim"]}.values()) / 1e6)
