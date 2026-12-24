"""A real job of N processes that loads its shards of a state saved in another layout, with PyTorch's DCP.
usage: dcp_job.py ENDPOINT STATE BUCKET LAYOUT(N or NxM) READER   READER: s3torch | fsspec | boxes
Prints wall time of dcp.load over all ranks, bytes over the loopback device, and whether every shard is right.
`boxes` is a DCP StorageReader of 30 lines: it asks ZeroS3 for exactly the regions that DCP's own plan names."""
import io, json, os, sys, time, datetime
KEY, SECRET = "AKIAZEROS3EXAMPLE01", "zeros3exampleSecretKeyForM1TestingOnly01"
sys.path.insert(0, os.path.join(os.path.dirname(os.path.abspath(__file__)), "../../DF162/code"))
import torch, torch.distributed as dist, torch.multiprocessing as mp
from torch.distributed.checkpoint.storage import StorageReader

class BoxReader(StorageReader):
    def __init__(self, ep, bucket):
        import botocore.session
        from botocore.auth import S3SigV4Auth
        from botocore.awsrequest import AWSRequest
        from botocore.credentials import Credentials
        import urllib3
        self.ep, self.bucket, self.http = ep, bucket, urllib3.PoolManager()
        def call(method, path, body=b"", headers={}):
            r = AWSRequest(method, ep + path, data=body, headers=dict(headers)); S3SigV4Auth(Credentials(KEY, SECRET), "s3", "us-east-1").add_auth(r)
            a = self.http.request(method, ep + path, body=body, headers=dict(r.headers))
            if a.status >= 300: raise IOError(f"{path}: {a.status} {a.data[:300]}")
            return a.data
        self.call = call
    def reset(self, checkpoint_id=None): pass
    @classmethod
    def validate_checkpoint_id(cls, checkpoint_id): return True
    def read_metadata(self, *a, **k):
        import pickle # PyTorch's own reader does the same: only for checkpoints one trusts
        return pickle.loads(self.call("GET", f"/{self.bucket}/.metadata"))
    def set_up_storage_reader(self, metadata, is_coordinator, *a, **k): self.meta = metadata
    def prepare_local_plan(self, plan): return plan
    def prepare_global_plan(self, plans): return plans
    def read_data(self, plan, planner):
        from safetensors.torch import load
        from torch.distributed.checkpoint.planner import LoadItemType
        want = []
        for i, q in enumerate(plan.items):
            if q.type == LoadItemType.BYTE_IO:
                x = self.meta.storage_data[q.storage_index]
                planner.load_bytes(q, io.BytesIO(self.call("GET", f"/{self.bucket}/{x.relative_path}", headers={"Range": f"bytes={x.offset}-{x.offset + x.length - 1}"})))
                continue
            at = [a + b for a, b in zip(q.storage_index.offset, q.storage_offsets)]
            want.append({"name": q.storage_index.fqn, "as": str(i), "from": at, "to": [a + n for a, n in zip(at, q.lengths)]})
        tree, _, gen = self.bucket.removeprefix("tree-").rpartition("-")
        got = load(self.call("POST", f"/_zeros3/v1/checkpoint?generation={gen}&tree={tree}", json.dumps({"tensors": want}).encode()))
        for i, q in enumerate(plan.items):
            if q.type != LoadItemType.BYTE_IO:
                planner.commit_tensor(q, planner.resolve_tensor(q).detach().copy_(got[str(i)]))
        f = torch.futures.Future(); f.set_result(None); return f

def rank(r, n, m, ep, state, bucket, reader, port, q):
    os.environ.update(MASTER_ADDR="127.0.0.1", MASTER_PORT=str(port), RANK=str(r), WORLD_SIZE=str(n * m), AWS_ACCESS_KEY_ID=KEY, AWS_SECRET_ACCESS_KEY=SECRET,
        AWS_ENDPOINT_URL=ep, AWS_REGION="us-east-1", AWS_DEFAULT_REGION="us-east-1", AWS_EC2_METADATA_DISABLED="true")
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
        if m > 1: local = local.chunk(m, 0)[c[0]] if local.size(0) >= m else local; pl.append(Shard(0) if t.size(0) >= m else Replicate())
        if a is None: pl.append(Replicate())
        else: local = local.chunk(n, a)[c[-1]]; pl.append(Shard(a))
        want[k] = local.contiguous().clone(); sd[k] = DTensor.from_local(torch.zeros_like(want[k]), mesh, pl, shape=t.shape, stride=t.stride())
    del full
    if reader == "s3torch":
        from s3torchconnector.dcp import S3StorageReader; from s3torchconnector import S3ClientConfig
        rd = S3StorageReader(region="us-east-1", path=f"s3://{bucket}/", s3client_config=S3ClientConfig(force_path_style=True))
    elif reader == "fsspec":
        from torch.distributed.checkpoint._fsspec_filesystem import FsspecReader
        rd = FsspecReader(f"s3://{bucket}", key=KEY, secret=SECRET, client_kwargs={"endpoint_url": ep})
    else: rd = BoxReader(ep, bucket)
    lo = lambda: int(next(l for l in open("/proc/net/dev") if l.strip().startswith("lo:")).split()[1])
    dist.barrier(); b, t = lo(), time.time()
    dcp.load(sd, storage_reader=rd)
    dist.barrier(); t, b = time.time() - t, lo() - b
    bits = lambda x: x.contiguous().view(-1).view(torch.uint8) if x.dim() else x.reshape(1).view(torch.uint8)
    bad = sum(not torch.equal(bits(want[k]), bits(sd[k].to_local() if isinstance(sd[k], DTensor) else sd[k])) for k in sd)
    q.put((r, t, b, bad, sum(x.nbytes for x in want.values())))
    dist.barrier(); dist.destroy_process_group()

if __name__ == "__main__":
    ep, state, bucket, lay, reader = sys.argv[1:6]; n, _, m = lay.partition("x"); n, m = int(n), int(m or 1)
    q = mp.get_context("spawn").SimpleQueue(); ctx = mp.spawn(rank, (n, m, ep, state, bucket, reader, 29500 + os.getpid() % 3000, q), nprocs=n * m, join=False)
    while not ctx.join(): pass # raises if a rank failed
    v = [q.get() for _ in range(n * m)]
    print(f"{reader:8s} {lay:4s} load {max(x[1] for x in v):6.2f} s  loopback {max(x[2] for x in v)/1e6:8.1f} MB  shards {sum(x[4] for x in v)/1e6:.1f} MB  wrong {sum(x[3] for x in v)}")
