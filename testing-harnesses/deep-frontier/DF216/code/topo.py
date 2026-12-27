"""Save one full state in real layouts with PyTorch's own writers.
usage: topo.py STATE.pt|MODEL.safetensors OUT LAYOUT...
LAYOUT: hf1  hf5 (5 files, index)  mpN (one safetensors per tensor parallel rank)  dcp:N[xM]  (N processes tensor parallel, M data
parallel rows of a mesh that shard dimension 0 as FSDP does)  dcphf:N (DCP's safetensors writer)"""
import json, os, sys, torch, torch.distributed as dist, torch.multiprocessing as mp
from safetensors.torch import load_file, save_file

ROW = ("attention.dense.weight", "dense_4h_to_h.weight", "o_proj.weight", "down_proj.weight")
COL = ("query_key_value", "dense_h_to_4h", "embed_in.weight", "embed_out.weight", "q_proj", "k_proj", "v_proj", "gate_proj", "up_proj", "embed_tokens.weight", "lm_head.weight")

def axis(name, t):
    n = name.removesuffix(".exp_avg").removesuffix(".exp_avg_sq")
    if t.dim() == 2 and n.endswith(ROW): return 1
    if t.dim() == 4 and t.size(0) > 1: return 1 if "conv2" in n else 0 # convolutions: by input or by output channels
    if t.dim() >= 1 and any(c in n for c in COL): return 0
    return None

def load(p):
    if p.endswith(".safetensors"): return load_file(p)
    d = torch.load(p, weights_only=True)
    return {**d["model"], **d["optim"]}

def part(t, dim, n, r):
    return t.chunk(n, dim)[r].contiguous().clone()

def _rank(r, n, m, state, out, hf, port):
    os.environ.update(MASTER_ADDR="127.0.0.1", MASTER_PORT=str(port), RANK=str(r), WORLD_SIZE=str(n * m))
    dist.init_process_group("gloo")
    import torch.distributed.checkpoint as dcp
    from torch.distributed.device_mesh import init_device_mesh
    from torch.distributed.tensor import DTensor, Shard, Replicate
    sd = load(state)
    mesh = init_device_mesh("cpu", (m, n) if m > 1 else (n,))
    c = mesh.get_coordinate()
    for k, t in sd.items():
        if t.dim() == 0: continue
        a, local, pl = axis(k, t), t, []
        if m > 1:
            local = local.chunk(m, 0)[c[0]] if local.size(0) >= m else local
            pl.append(Shard(0) if t.size(0) >= m else Replicate())
        if a is None: pl.append(Replicate())
        else:
            local = local.chunk(n, a)[c[-1]]; pl.append(Shard(a))
        sd[k] = DTensor.from_local(local.contiguous().clone(), mesh, pl, shape=t.shape, stride=t.stride())
    if hf:
        from torch.distributed.checkpoint.hf_storage import HuggingFaceStorageWriter
        dcp.save(sd, storage_writer=HuggingFaceStorageWriter(out, fqn_to_index_mapping={k: 1 for k in sd}, save_distributed=True))
    else:
        dcp.save(sd, checkpoint_id=out)
    dist.destroy_process_group()

if __name__ == "__main__":
    state, base = sys.argv[1:3]
    for i, l in enumerate(sys.argv[3:]):
        out = f"{base}/{l.replace(':', '')}"
        os.makedirs(out, exist_ok=True)
        if l.startswith("dcp"):
            kind, g = l.split(":"); n, _, m = g.partition("x"); n, m = int(n), int(m or 1)
            mp.spawn(_rank, (n, m, state, out, kind == "dcphf", 29500 + os.getpid() % 2000 + i), nprocs=n * m)
            continue
        sd = load(state)
        if l == "hf1": save_file(sd, f"{out}/model.safetensors", {"format": "pt"})
        elif l.startswith("hf"):
            n = int(l[2:]); total = sum(t.nbytes for t in sd.values()); files = [{}]; size = 0
            for k in sorted(sd, key=lambda k: k[::-1]): # another order than the source's
                if size > total / n and len(files) < n: files.append({}); size = 0
                files[-1][k] = sd[k]; size += sd[k].nbytes
            wm = {}
            for j, f in enumerate(files):
                name = f"model-{j+1:05d}-of-{len(files):05d}.safetensors"; save_file(f, f"{out}/{name}", {"format": "pt"}); wm.update({k: name for k in f})
            json.dump({"metadata": {"total_size": total}, "weight_map": wm}, open(f"{out}/model.safetensors.index.json", "w"), indent=2)
        elif l.startswith("mp"):
            n = int(l[2:])
            for r in range(n):
                save_file({k: (t if axis(k, t) is None else part(t, axis(k, t), n, r)) for k, t in sd.items()}, f"{out}/mp_rank_{r:02d}.safetensors", {"format": "pt"})
        else: sys.exit("layout " + l)
