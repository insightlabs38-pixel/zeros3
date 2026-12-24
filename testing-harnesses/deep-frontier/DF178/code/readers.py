"""Unmodified framework readers over a generation's S3 names, against the state they were saved from.
usage: readers.py ENDPOINT STATE BUCKET READER...
READER: list  boto (every file, SHA-256 against DIR given as boto:DIR)  dcp-s3torch  dcp-fsspec  runai  safetensors-fsspec"""
import os, sys, time, hashlib, resource
os.environ.setdefault("AWS_ACCESS_KEY_ID", "AKIAZEROS3EXAMPLE01"); os.environ.setdefault("AWS_SECRET_ACCESS_KEY", "zeros3exampleSecretKeyForM1TestingOnly01")
EP, STATE, BUCKET = sys.argv[1:4]
os.environ.update(AWS_ENDPOINT_URL=EP, AWS_REGION="us-east-1", AWS_DEFAULT_REGION="us-east-1", RUNAI_STREAMER_S3_USE_VIRTUAL_ADDRESSING="0", AWS_EC2_METADATA_DISABLED="true")
import torch
from safetensors.torch import load_file
bits = lambda t: t.contiguous().view(-1).view(torch.uint8) if t.dim() else t.reshape(1).view(torch.uint8)

def boto():
    import boto3
    from botocore.config import Config
    return boto3.client("s3", endpoint_url=EP, config=Config(s3={"addressing_style": "path"}))

def dcp_load(reader, want):
    import torch.distributed.checkpoint as dcp
    got = {k: torch.zeros_like(v) for k, v in want.items()}
    dcp.load(got, storage_reader=reader, no_dist=True)
    return got

def run(what, want):
    what, _, arg = what.partition(":")
    if what == "list":
        for p in boto().get_paginator("list_objects_v2").paginate(Bucket=BUCKET, PaginationConfig={"PageSize": 3}):
            for o in p.get("Contents", []): print("  ", o["Key"], o["Size"], o["ETag"])
        return None
    if what == "boto":
        s3 = boto()
        for d, _, fs in os.walk(arg):
            for f in fs:
                p = os.path.join(d, f)
                assert hashlib.sha256(s3.get_object(Bucket=BUCKET, Key=os.path.relpath(p, arg))["Body"].read()).digest() == hashlib.sha256(open(p, "rb").read()).digest(), f
        return None
    if what == "dcp-s3torch":
        from s3torchconnector.dcp import S3StorageReader
        from s3torchconnector import S3ClientConfig
        return dcp_load(S3StorageReader(region="us-east-1", path=f"s3://{BUCKET}/", s3client_config=S3ClientConfig(force_path_style=True)), want)
    if what == "dcp-fsspec":
        from torch.distributed.checkpoint._fsspec_filesystem import FsspecReader
        return dcp_load(FsspecReader(f"s3://{BUCKET}", key=os.environ["AWS_ACCESS_KEY_ID"], secret=os.environ["AWS_SECRET_ACCESS_KEY"], client_kwargs={"endpoint_url": EP}), want)
    if what == "runai":
        from runai_model_streamer import SafetensorsStreamer
        got = {}
        keys = [o["Key"] for o in boto().list_objects_v2(Bucket=BUCKET)["Contents"] if o["Key"].endswith(".safetensors")]
        with SafetensorsStreamer() as s:
            s.stream_files([f"s3://{BUCKET}/{k}" for k in keys])
            for k, t in s.get_tensors(): got[k] = t.clone()
        return got
    if what == "safetensors-fsspec":
        import fsspec, json, struct
        fs = fsspec.filesystem("s3", key=os.environ["AWS_ACCESS_KEY_ID"], secret=os.environ["AWS_SECRET_ACCESS_KEY"], client_kwargs={"endpoint_url": EP})
        got = {}
        from safetensors.torch import load
        for k in fs.glob(f"{BUCKET}/*.safetensors"): got.update(load(fs.cat_file(k)))
        return got
    sys.exit("reader " + what)

want = load_file(STATE); bad = 0
for w in sys.argv[4:]:
    t = time.time(); got = run(w, want); t = time.time() - t
    if got is None: print(f"{w}: ok {t:.2f} s"); continue
    diff = [k for k in want if k not in got or got[k].shape != want[k].shape or not torch.equal(bits(want[k]), bits(got[k]))]
    bad += len(diff); print(f"{w}: {len(got)} tensors, {len(diff)} differ, {t:.2f} s")
sys.exit(bool(bad))
