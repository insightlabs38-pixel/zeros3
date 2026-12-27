"""A real job of N processes that loads its shards of a state saved in another layout, with PyTorch's DCP (after DF178's).
usage: dcp_job.py ENDPOINT STATE TREE GEN LAYOUT(N or NxM or rN: N replicas of TP 1) READER   READER: boxes | group
Prints wall time of dcp.load over all ranks, bytes over the loopback device, and whether every shard is right.
`boxes`: each rank asks for exactly the regions of its own plan (DF178). `group`: the coordinator, which sees every rank's plan,
makes one group of them; each rank then reads its own file of the group."""
import dataclasses, io, json, os, sys, time
KEY, SECRET = "AKIAZEROS3EXAMPLE01", "zeros3exampleSecretKeyForM1TestingOnly01"
sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
import torch, torch.distributed as dist, torch.multiprocessing as mp
from torch.distributed.checkpoint.storage import StorageReader

class BoxReader(StorageReader):
    def __init__(self, ep, tree, gen, group=False):
        import urllib3
        from botocore.auth import S3SigV4Auth
        from botocore.awsrequest import AWSRequest
        from botocore.credentials import Credentials
        self.ep, self.tree, self.gen, self.group, http = ep, tree, gen, group, urllib3.PoolManager()
        def call(method, path, body=b"", headers={}):
            r = AWSRequest(method, ep + path, data=body, headers=dict(headers)); S3SigV4Auth(Credentials(KEY, SECRET), "s3", "us-east-1").add_auth(r)
            a = http.request(method, ep + path, body=body, headers=dict(r.headers))
            if a.status >= 300: raise IOError(f"{path}: {a.status} {a.data[:300]}")
            return a.data
        self.call, self.bucket = call, f"tree-{tree}-{gen}"
    def reset(self, checkpoint_id=None): pass
    @classmethod
    def validate_checkpoint_id(cls, checkpoint_id): return True
    def read_metadata(self, *a, **k):
        import pickle # PyTorch's own reader does the same: only for checkpoints one trusts
        return pickle.loads(self.call("GET", f"/{self.bucket}/.metadata"))
    def set_up_storage_reader(self, metadata, is_coordinator, *a, **k): self.meta = metadata
    def prepare_local_plan(self, plan): return plan
    def boxes(self, plan):
        from torch.distributed.checkpoint.planner import LoadItemType
        want = []
        for i, q in enumerate(plan.items):
            if q.type == LoadItemType.BYTE_IO: continue
            at = [a + b for a, b in zip(q.storage_index.offset, q.storage_offsets)]
            want.append({"name": q.storage_index.fqn, "as": str(i), "from": at, "to": [a + n for a, n in zip(at, q.lengths)]})
        return want
    def prepare_global_plan(self, plans):
        if not self.group: return plans
        body = {"consumers": [{"name": f"rank{r}", "tensors": self.boxes(p)} for r, p in enumerate(plans)]}
        g = json.loads(self.call("POST", f"/_zeros3/v1/checkpoint?generation={self.gen}&tree={self.tree}&group=1", json.dumps(body).encode()))["group"]
        return [dataclasses.replace(p, storage_data=(g, f"rank{r}")) for r, p in enumerate(plans)]
    def read_data(self, plan, planner):
        from safetensors.torch import load
        from torch.distributed.checkpoint.planner import LoadItemType
        for q in plan.items:
            if q.type == LoadItemType.BYTE_IO:
                x = self.meta.storage_data[q.storage_index]
                planner.load_bytes(q, io.BytesIO(self.call("GET", f"/{self.bucket}/{x.relative_path}", headers={"Range": f"bytes={x.offset}-{x.offset + x.length - 1}"})))
        if self.group:
            g, me = plan.storage_data
            got = load(self.call("GET", f"/_zeros3/v1/checkpoint?group={g}&consumer={me}"))
        else:
            got = load(self.call("POST", f"/_zeros3/v1/checkpoint?generation={self.gen}&tree={self.tree}", json.dumps({"tensors": self.boxes(plan)}).encode()))
        for i, q in enumerate(plan.items):
            if q.type != LoadItemType.BYTE_IO:
                planner.commit_tensor(q, planner.resolve_tensor(q).detach().copy_(got[str(i)]))
        f = torch.futures.Future(); f.set_result(None); return f

def rank(r, n, m, rep, ep, state, tree, gen, reader, port, q):
    os.environ.update(MASTER_ADDR="127.0.0.1", MASTER_PORT=str(port), RANK=str(r), WORLD_SIZE=str(n * m))
    torch.set_num_threads(1)
    dist.init_process_group("gloo")
    import torch.distributed.checkpoint as dcp
    from torch.distributed.device_mesh import init_device_mesh
    from torch.distributed.tensor import DTensor, Shard, Replicate
    from topo import load, axis
    full = load(state); mesh = init_device_mesh("cpu", (m, n) if m > 1 else (n,)); c = mesh.get_coordinate(); sd, want = {}, {}
    for k, t in full.items():
        if t.dim() == 0: sd[k], want[k] = torch.zeros_like(t), t; continue
        a, local, pl = axis(k, t), t, []
        if m > 1: # replicas (rep) or FSDP rows of a mesh
            if rep: pl.append(Replicate())
            else: local = local.chunk(m, 0)[c[0]] if local.size(0) >= m else local; pl.append(Shard(0) if t.size(0) >= m else Replicate())
        if a is None or n == 1: pl.append(Replicate())
        else: local = local.chunk(n, a)[c[-1]]; pl.append(Shard(a))
        want[k] = local.contiguous().clone(); sd[k] = DTensor.from_local(torch.zeros_like(want[k]), mesh, pl, shape=t.shape, stride=t.stride())
    del full
    rd = BoxReader(ep, tree, gen, reader == "group")
    lo = lambda: int(next(l for l in open("/proc/net/dev") if l.strip().startswith("lo:")).split()[1])
    dist.barrier(); b, t = lo(), time.time()
    dcp.load(sd, storage_reader=rd)
    dist.barrier(); t, b = time.time() - t, lo() - b
    bits = lambda x: x.contiguous().view(-1).view(torch.uint8) if x.dim() else x.reshape(1).view(torch.uint8)
    bad = sum(not torch.equal(bits(want[k]), bits(sd[k].to_local() if isinstance(sd[k], DTensor) else sd[k])) for k in sd)
    q.put((r, t, b, bad, sum(x.nbytes for x in want.values())))
    dist.barrier(); dist.destroy_process_group()

if __name__ == "__main__":
    ep, state, tree, gen, lay, reader = sys.argv[1:7]
    rep = lay.startswith("r")
    if rep: n, m = int(lay.lstrip("r").partition("x")[2] or 1), int(lay.lstrip("r").partition("x")[0])
    else: n, _, m = lay.partition("x"); n, m = int(n), int(m or 1)
    pid = open(f"/home/user/df216/pid.{ep.rsplit(':', 1)[1]}").read().strip()
    cpu = lambda: sum(int(x) for x in open(f"/proc/{pid}/stat").read().rsplit(")", 1)[1].split()[11:13]) / os.sysconf("SC_CLK_TCK")
    c0 = cpu()
    q = mp.get_context("spawn").SimpleQueue(); ctx = mp.spawn(rank, (n, m, rep, ep, state, tree, gen, reader, 29500 + os.getpid() % 3000, q), nprocs=n * m, join=False)
    while not ctx.join(): pass # raises if a rank failed
    v = [q.get() for _ in range(n * m)]
    print(json.dumps({"reader": reader, "layout": lay, "load_s": round(max(x[1] for x in v), 3), "loopback_MB": round(max(x[2] for x in v) / 1e6, 1),
                      "shards_MB": round(sum(x[4] for x in v) / 1e6, 1), "wrong": sum(x[3] for x in v), "server_cpu": round(cpu() - c0, 2)}))
