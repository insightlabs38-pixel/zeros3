"""Inputs of the lab, from public data: three checkpoint states and two corpora.

make_data.py SAFETENSORS TINYSTORIES OUT
  ckpt1  pythia-70m as published (one Safetensors file)
  ckpt2  the same state as PyTorch's distributed checkpoint (dcp.save, one process): another layout, the same tensors
  ckpt3  one AdamW step on a batch of the corpus, as three Safetensors files with an index: other values, another layout
  corpus1  TinyStories (validation), 1000 stories per WebDataset tar: KEY.txt and KEY.json; order.txt names the shards
  corpus2  corpus1 without shard 3, with a new one (stories lowercased), and story 10 of shard 5 changed
"""
import io, json, os, sys, tarfile
import torch
from safetensors.torch import load_file, save_file
import torch.distributed.checkpoint as dcp

src, stories_path, out = sys.argv[1:4]
os.makedirs(out, exist_ok=True)
state = load_file(src)
os.makedirs(f"{out}/ckpt1", exist_ok=True)
os.system(f"cp {src} {out}/ckpt1/model.safetensors")
dcp.save({k: v.clone() for k, v in state.items()}, storage_writer=dcp.FileSystemWriter(f"{out}/ckpt2"), no_dist=True)

stories = [s.strip() for s in open(stories_path, encoding="utf-8").read().split("<|endoftext|>") if s.strip()]

def shard(path, items):
    with tarfile.open(path, "w", format=tarfile.USTAR_FORMAT) as t:
        for key, text in items:
            for ext, b in (("txt", text.encode()), ("json", json.dumps({"key": key, "chars": len(text)}).encode())):
                i = tarfile.TarInfo(f"{key}.{ext}"); i.size, i.mtime, i.mode = len(b), 1700000000, 0o644
                t.addfile(i, io.BytesIO(b))

def corpus(d, groups):
    os.makedirs(d, exist_ok=True)
    names = []
    for n, items in groups:
        names.append(f"shards/shard-{n:04d}.tar")
        os.makedirs(f"{d}/shards", exist_ok=True)
        shard(f"{d}/{names[-1]}", items)
    open(f"{d}/order.txt", "w").write("\n".join(names) + "\n")

per = 1000
groups = [(i, [(f"{i:04d}/{j:06d}", s) for j, s in enumerate(stories[i * per:(i + 1) * per])]) for i in range((len(stories) + per - 1) // per)]
corpus(f"{out}/corpus1", groups)
g2 = [g for g in groups if g[0] != 3]
g2 = [(n, [(k, s + " The end." if (n == 5 and j == 10) else s) for j, (k, s) in enumerate(items)]) for n, items in g2]
g2.append((len(groups), [(f"{len(groups):04d}/{j:06d}", s.lower()) for j, s in enumerate(stories[:per])]))
corpus(f"{out}/corpus2", g2)

# one step of AdamW on the input embedding and the first layer, on bytes of the corpus as tokens
torch.manual_seed(0)
p = {k: v.float().clone().requires_grad_(k.startswith("gpt_neox.embed_in") or ".layers.0." in k) for k, v in state.items()}
emb = p["gpt_neox.embed_in.weight"]
ids = torch.tensor(list(stories[0].encode()[:64])) % emb.shape[0]
loss = (emb[ids] @ p["gpt_neox.layers.0.mlp.dense_h_to_4h.weight"].T).pow(2).mean()
loss.backward()
opt = torch.optim.AdamW([v for v in p.values() if v.requires_grad], lr=1e-4)
opt.step()
new = {k: v.detach().to(state[k].dtype).contiguous() for k, v in p.items()}
os.makedirs(f"{out}/ckpt3", exist_ok=True)
keys = sorted(new)
idx = {}
for i in range(3):
    part = keys[i::3]
    f = f"model-{i + 1:05d}-of-00003.safetensors"
    save_file({k: new[k] for k in part}, f"{out}/ckpt3/{f}", metadata={"format": "pt"})
    idx.update({k: f for k in part})
json.dump({"metadata": {}, "weight_map": idx}, open(f"{out}/ckpt3/model.safetensors.index.json", "w"))
changed = [k for k in keys if not torch.equal(new[k], state[k])]
print(json.dumps({"tensors": len(keys), "changed_by_the_step": len(changed), "stories": len(stories), "shards": len(groups)}))
