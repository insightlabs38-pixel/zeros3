#!/usr/bin/env python3
"""Extract bounded, original-dtype checkpoint regions from pinned public sources."""

import argparse
import collections
from concurrent.futures import ThreadPoolExecutor
import csv
import hashlib
import io
import json
import math
from pathlib import Path
import pickle
import pickletools
import re
import struct
import time
import urllib.error
import urllib.parse
import urllib.request
import zipfile

MAX_RANGE = 1 << 20
MAX_SOURCE_READ = 12 << 20
WEIGHT_REGIONS = (
    "model.embed_tokens.weight",
    "model.layers.0.self_attn.q_proj.weight",
    "model.layers.0.self_attn.v_proj.weight",
    "model.layers.0.mlp.gate_proj.weight",
    "model.layers.0.mlp.down_proj.weight",
    "model.layers.11.self_attn.o_proj.weight",
    "model.layers.11.mlp.up_proj.weight",
)
WIDTH = {"BF16": 2, "F16": 2, "F32": 4}


def sha(data):
    return hashlib.sha256(data).hexdigest()


class Remote:
    def __init__(self, source):
        assert re.fullmatch("[0-9a-f]{40}", source["revision"])
        relative = urllib.parse.quote(source["path"], safe="/")
        repo = source["repository"]
        self.url = f'https://huggingface.co/{repo}/resolve/{source["revision"]}/{relative}'
        self.size = int(source["source_bytes"])
        self.transferred = 0
        self.pos = 0

    def take(self, start, length):
        if not 0 <= start <= self.size or not 0 <= length <= MAX_RANGE or start + length > self.size:
            raise ValueError("requested range is out of bounds")
        if length == 0:
            return b""
        self.transferred += length
        if self.transferred > MAX_SOURCE_READ:
            raise ValueError("source exceeded its sampling budget")
        end = start + length - 1
        span = f"{start}-{end}"
        request = urllib.request.Request(
            f"{self.url}?download=true&df7range={span}",
            headers={"Range": f"bytes={span}", "Accept-Encoding": "identity"},
        )
        for retry in range(3):
            try:
                with urllib.request.urlopen(request, timeout=25) as response:
                    expected = f"bytes {span}/{self.size}"
                    if response.status != 206 or response.headers.get("Content-Range") != expected:
                        raise ValueError(f"source returned a different extent than {expected}")
                    data = response.read(length + 1)
                if len(data) != length:
                    raise ValueError(f"source returned {len(data)} bytes for a {length}-byte region")
                return data
            except (TimeoutError, urllib.error.URLError):
                if retry == 2:
                    raise
                time.sleep(2 ** retry)
        raise RuntimeError("range retry failed")

    # zipfile only seeks and reads archive metadata through this adapter.
    def seek(self, offset, whence=io.SEEK_SET):
        origin = {io.SEEK_SET: 0, io.SEEK_CUR: self.pos, io.SEEK_END: self.size}[whence]
        self.pos = origin + offset
        if self.pos < 0:
            raise OSError("negative archive offset")
        return self.pos

    def tell(self):
        return self.pos

    def read(self, count=-1):
        remaining = self.size - self.pos
        n = max(0, remaining if count < 0 else min(remaining, count))
        data = self.take(self.pos, n)
        self.pos += n
        return data

    def seekable(self):
        return True


def region(name, dtype, shape, start, data, **details):
    return dict(
        name=name, dtype=dtype, sample_shape=shape, source_offset=start,
        length=len(data), sha256=sha(data), **details,
    ), data


def sample_weights(source):
    length, = struct.unpack("<Q", source.take(0, 8))
    if length == 0 or length > 128 << 10:
        raise ValueError("unexpected Safetensors header extent")
    header = source.take(8, length)
    tensors = json.loads(header)
    for name in WEIGHT_REGIONS:
        tensor = tensors[name]
        rows, columns = tensor["shape"]
        row_bytes = columns * WIDTH[tensor["dtype"]]
        selected_rows = min(rows // 2, max(1, 128 * 1024 // row_bytes))
        begin, end = tensor["data_offsets"]
        if end - begin != rows * columns * WIDTH[tensor["dtype"]]:
            raise ValueError(f"invalid extent for {name}")
        # Compare a contiguous leading neighborhood and the middle of each
        # tensor, retaining complete rows for channel-aware analysis.
        for first_row in (0, rows // 2):
            if first_row + selected_rows > rows:
                raise ValueError(f"selection would exceed {name}")
            stride = columns * WIDTH[tensor["dtype"]]
            start = 8 + length + begin + first_row * stride
            yield region(
                f"{name}@{first_row}", tensor["dtype"], [selected_rows, columns], start,
                source.take(start, selected_rows * stride),
                source_tensor=name, source_shape=tensor["shape"], first_row=first_row,
                source_metadata_sha256=sha(header),
            )


# This static loader interprets the small pinned DeepSpeed pickle as inert
# metadata. It does not import DeepSpeed or Torch, instantiate their objects,
# or resolve any callable from the serialized module names.
Storage = collections.namedtuple("Storage", "member elements")
Tensor = collections.namedtuple("Tensor", "storage offset shape strides")
FLOAT_STORAGE = object()


class LossScalerMetadata:
    pass


def tensor_metadata(storage, offset, shape, strides, requires_grad, hooks):
    if not isinstance(storage, Storage) or not isinstance(requires_grad, bool) or len(shape) != len(strides):
        raise ValueError("unsupported optimizer tensor metadata")
    return Tensor(storage, offset, tuple(shape), tuple(strides))


class OptimizerMetadata(pickle.Unpickler):
    def find_class(self, module, name):
        allowed = {
            ("collections", "OrderedDict"): collections.OrderedDict,
            ("deepspeed.runtime.fp16.loss_scaler", "DynamicLossScaler"): LossScalerMetadata,
            ("torch", "FloatStorage"): FLOAT_STORAGE,
            ("torch._utils", "_rebuild_tensor_v2"): tensor_metadata,
        }
        if (module, name) not in allowed:
            raise ValueError(f"unsupported metadata reference {module}.{name}")
        return allowed[module, name]

    def persistent_load(self, token):
        kind, store, member, device, elements = token
        if kind != "storage" or store is not FLOAT_STORAGE or not member.isdecimal():
            raise ValueError("unsupported optimizer storage metadata")
        if not isinstance(elements, int) or not 0 < elements <= 512 << 20:
            raise ValueError("unsupported optimizer storage extent")
        return Storage(member, elements)


def optimizer_layout(raw):
    permitted = {
        "PROTO", "EMPTY_DICT", "BINPUT", "BINUNICODE", "BININT1", "BININT2",
        "BININT", "BINFLOAT", "NEWTRUE", "NEWFALSE", "NONE", "MARK", "GLOBAL",
        "EMPTY_TUPLE", "EMPTY_LIST", "TUPLE", "TUPLE1", "TUPLE2", "TUPLE3",
        "BINGET", "BINPERSID", "SETITEM", "SETITEMS", "APPEND", "APPENDS",
        "REDUCE", "NEWOBJ", "BUILD", "STOP",
    }
    for opcode, _, _ in pickletools.genops(raw):
        if opcode.name not in permitted:
            raise ValueError(f"unsupported optimizer metadata opcode {opcode.name}")
    return OptimizerMetadata(io.BytesIO(raw)).load()["optimizer_state_dict"]


def sample_moments(source):
    with zipfile.ZipFile(source) as zf:
        metadata = next(x for x in zf.infolist() if x.filename.endswith("/data.pkl"))
        if metadata.file_size > 64 << 10:
            raise ValueError("optimizer metadata too large")
        raw = zf.read(metadata)
        model = optimizer_layout(raw)
        directory = metadata.filename.rsplit("/", 1)[0]
        adam = model["base_optimizer_state"]
        if len(adam) != 1 or len(model["single_partition_of_fp32_groups"]) != 1:
            raise ValueError("unexpected partition layout")
        slot = adam[0]
        states = {
            "exp_avg": slot["exp_avg"],
            "exp_avg_sq": slot["exp_avg_sq"],
            "master_weight": model["single_partition_of_fp32_groups"][0],
        }
        for name, tensor in states.items():
            if not isinstance(tensor, Tensor) or len(tensor.shape) != 1 or tensor.strides != (1,):
                raise ValueError(f"non-contiguous partition entry {name}")
            member = zf.getinfo(f"{directory}/data/{tensor.storage.member}")
            if member.compress_type != zipfile.ZIP_STORED or member.file_size != 4 * tensor.storage.elements:
                raise ValueError(f"unsupported ZIP storage for {name}")
            local = source.take(member.header_offset, 30)
            if local[:4] != b"PK\x03\x04":
                raise ValueError("invalid ZIP member header")
            namesize, extrasize = struct.unpack_from("<HH", local, 26)
            member_start = member.header_offset + 30 + namesize + extrasize
            elements, = tensor.shape
            if tensor.offset < 0 or tensor.offset + elements > tensor.storage.elements:
                raise ValueError(f"invalid tensor extent for {name}")
            n = 64 * 1024
            for first in (0, elements // 4, elements // 2, 3 * elements // 4):
                if first + n > elements:
                    raise ValueError(f"requested region exceeds {name}")
                start = member_start + (tensor.offset + first) * 4
                yield region(
                    f"{name}@{first}", "F32", [n], start, source.take(start, n * 4),
                    source_tensor=name, source_shape=list(tensor.shape), first_word=first,
                    source_archive_member=member.filename, rank=0,
                    source_partition_count=model["partition_count"],
                    source_metadata_sha256=sha(raw),
                )


def canonical_file(samples):
    desc = {}
    offset = 0
    for meta, data in samples:
        name = meta["name"]
        end = offset + len(data)
        if name in desc or len(data) != math.prod(meta["sample_shape"]) * WIDTH[meta["dtype"]]:
            raise ValueError("invalid or duplicate sample extent")
        desc[name] = {
            "dtype": meta["dtype"], "shape": meta["sample_shape"],
            "data_offsets": [offset, end],
        }
        offset = end
    header = json.dumps(desc, separators=(",", ":"), ensure_ascii=True).encode()
    header += b" " * (-len(header) % 8)
    return struct.pack("<Q", len(header)) + header + b"".join(data for _, data in samples)


def capture(row, root, expected):
    remote = Remote(row)
    make_sample = sample_weights if row["kind"] == "weights" else sample_moments
    samples = list(make_sample(remote))
    output = canonical_file(samples)
    record = {
        **row, "sample_bytes": len(output), "sample_sha256": sha(output),
        "regions": [meta for meta, _ in samples],
    }
    ident = row["lineage"], row["step"]
    if expected is not None and expected.get(ident) != record:
        raise ValueError(f"pinned sample differs: {ident}")
    dest = root / row["lineage"]
    dest.mkdir(parents=True, exist_ok=True)
    (dest / f'{row["step"]}.safetensors').write_bytes(output)
    print(*ident, record["sample_bytes"], record["sample_sha256"], flush=True)
    return record


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("split", choices=("development", "confirmation"))
    parser.add_argument("output", type=Path)
    parser.add_argument("--expected", type=Path)
    parser.add_argument("--record", type=Path)
    args = parser.parse_args()
    if args.expected is None and args.record is None:
        parser.error("pass --expected to verify pins or --record to capture them")
    expected = None
    if args.expected:
        expected = {(r["lineage"], r["step"]): r for r in json.loads(args.expected.read_text())}
    with Path(__file__).with_name("sources.tsv").open() as handle:
        rows = [row for row in csv.DictReader(handle, delimiter="\t") if row["split"] == args.split]
    with ThreadPoolExecutor(max_workers=4) as pool:
        records = list(pool.map(lambda row: capture(row, args.output, expected), rows))
    if args.record:
        args.record.write_text(json.dumps(records, indent=2, sort_keys=True) + "\n")


if __name__ == "__main__":
    main()
