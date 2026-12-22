"""DF133 producer-side helpers: ordinary NumPy files with exact source recipes.

The generator state is public recipe data, not a secret or key. This module
never sends network requests. A receipt is written last; incomplete folders
lack a receipt. The caller chooses a new destination directory.
"""
from __future__ import annotations
import base64
import hashlib
import io
import json
import math
import operator
from pathlib import Path
from typing import Iterable
import numpy as np

def _literal(data: bytes) -> dict:
    return {"literal": base64.b64encode(data).decode("ascii")}

def _shape(shape) -> tuple[int, ...]:
    if isinstance(shape, (int, np.integer)):
        shape = (shape,)
    out = tuple(operator.index(x) for x in shape)
    if any(x < 0 for x in out):
        raise ValueError("negative array dimension")
    return out

def _header(shape, dtype) -> bytes:
    b = io.BytesIO()
    np.lib.format.write_array_header_1_0(
        b, {"descr": np.lib.format.dtype_to_descr(dtype), "fortran_order": False, "shape": shape}
    )
    result = b.getvalue()
    if len(result) > 65536:
        raise ValueError("NPY header exceeds source literal budget")
    return result

def _publish(folder, header, segments, chunks: Iterable[bytes]) -> dict:
    """Write one ordinary file and publish its exact receipt only at completion."""
    folder = Path(folder)
    folder.mkdir(parents=False, exist_ok=False)
    data, recipe, receipt = (folder / n for n in ("array.npy", "source.json", "receipt.json"))
    h = hashlib.sha256()
    total = 0
    try:
        with data.open("xb") as f:
            f.write(header)
            h.update(header)
            total += len(header)
            for chunk in chunks:
                f.write(chunk)
                h.update(chunk)
                total += len(chunk)
        segs = [_literal(header), *segments]
        logical = sum(len(base64.b64decode(s["literal"])) if "literal" in s else s["bytes"] for s in segs)
        literals = sum(len(base64.b64decode(s["literal"])) for s in segs if "literal" in s)
        if logical != total or literals > 65536:
            raise ValueError("recipe length or literal budget mismatch")
        recipe.write_text(json.dumps({"segments": segs}, separators=(",", ":")) + "\n", encoding="utf-8")
        result = {"data": data.name, "recipe": recipe.name, "sha256": h.hexdigest(), "bytes": total}
        # Receipt is the completion marker, not a claim that the server has accepted the source.
        temp = folder / ".receipt.tmp"
        temp.write_text(json.dumps(result, separators=(",", ":")) + "\n", encoding="utf-8")
        temp.rename(receipt)
        return result
    except BaseException:
        for path in (data, recipe, folder / ".receipt.tmp"):
            if path.exists():
                path.unlink()
        # Directory was created exclusively by this call; never remove another file.
        try:
            folder.rmdir()
        except OSError:
            pass
        raise

def _public_state(rng, dtype: np.dtype) -> dict:
    state = rng.bit_generator.state
    name = state["bit_generator"]
    if name in ("PCG64", "PCG64DXSM"):
        v = state["state"]
        return {"generator": name.lower(), "state": [str(v["state"])], "inc": str(v["inc"]), "as": dtype.str}
    if name == "Philox":
        if state["buffer_pos"] != 4:
            raise ValueError("Philox has unread buffered words")
        v = state["state"]
        c = (sum(int(x) << (64 * i) for i, x in enumerate(v["counter"])) + 1) % (1 << 256)
        return {"generator": "philox4x64", "state": [str((c >> (64 * i)) & ((1 << 64) - 1)) for i in range(4)],
                "key": [str(int(x)) for x in v["key"]], "as": dtype.str}
    raise ValueError("this helper supports PCG64, PCG64DXSM and Philox; use a separate recipe for other producers")

def _uniform_prefix(rng, dtype, count):
    """Consume only cached words that the ordinary generator would return next."""
    state = rng.bit_generator.state
    name = state["bit_generator"]
    if name not in ("PCG64", "PCG64DXSM", "Philox"):
        raise ValueError("unsupported public generator")
    out = []
    if dtype.itemsize == 4 and state.get("has_uint32", 0) and count:
        a = rng.random(1, dtype=np.float32)
        out.append(a.tobytes())
        count -= 1
    state = rng.bit_generator.state
    if name == "Philox" and count:
        remaining = 4 - state["buffer_pos"]
        n = min(count, remaining * (8 // dtype.itemsize))
        if n:
            a = rng.random(n, dtype=dtype.type)
            out.append(a.tobytes())
            count -= n
    return b"".join(out), count

def write_uniform_npy(folder, rng: np.random.Generator, shape, *, dtype="<f8", block_elements=1 << 17):
    """Write NumPy uniform data with an exact seekable recipe and independent file SHA.

    Uses caller-owned RNG and advances it as ordinary random() would. No generator
    seeding is reconstructed. Cached partial words preceding the aligned state are
    stored as small literals. For float32, odd blocks are allowed because NumPy
    retains the pending half-word across calls.
    """
    shape = _shape(shape)
    dt = np.dtype(dtype)
    if dt.str not in ("<f4", "<f8"):
        raise ValueError("DF133 uniform format writes little-endian float32/float64")
    block_elements = operator.index(block_elements)
    if block_elements <= 0:
        raise ValueError("positive block size required")
    header = _header(shape, dt)
    count = math.prod(shape)
    if Path(folder).exists():
        raise FileExistsError(folder)
    prefix, left = _uniform_prefix(rng, dt, count)
    segments = [_literal(prefix)] if prefix else []
    if left:
        segments.append({"bytes": left * dt.itemsize, "random": _public_state(rng, dt)})
    def chunks():
        if prefix:
            yield prefix
        for i in range(0, left, block_elements):
            yield rng.random(min(block_elements, left-i), dtype=dt.type).tobytes()
    return _publish(folder, header, segments, chunks())

def write_affine_npy(folder, shape, *, dtype="<i8", start=0, step=1, block_elements=1 << 17):
    """An integer affine producer with exact modular arithmetic at the dtype width.

    The operations are NumPy unsigned-word add/multiply followed by a dtype cast.
    No implicit inference from arbitrary data is made. Signed/unsigned, both endian
    orders, and wraparound are explicit, including negative steps.
    """
    shape = _shape(shape)
    dt = np.dtype(dtype)
    if dt.kind not in ("i", "u") or dt.itemsize not in (1, 2, 4, 8):
        raise ValueError("integer dtype of width 1, 2, 4 or 8 required")
    start, step, block_elements = map(operator.index, (start, step, block_elements))
    if block_elements <= 0:
        raise ValueError("positive block size required")
    count = math.prod(shape)
    header = _header(shape, dt)
    mask = (1 << (8 * dt.itemsize)) - 1
    start, step = start & mask, step & mask
    typ = dt.str if dt.itemsize > 1 else "<" + dt.kind + "1"
    segs = [{"bytes": count * dt.itemsize, "table": {"row": dt.itemsize,
             "fields": [{"type": typ, "start": str(start), "step": str(step)}]}}] if count else []
    def chunks():
        for i in range(0, count, block_elements):
            n = min(block_elements, count - i)
            a = np.arange(i, i+n, dtype=np.uint64)
            a *= np.uint64(step)
            a += np.uint64(start)
            yield a.astype(dt, copy=False).tobytes()
    return _publish(folder, header, segs, chunks())
