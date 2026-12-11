"""Measure physical file allocation for isolated multipart-page width models."""
import hashlib
import json
import os
from pathlib import Path
import struct
import tempfile

ROW = struct.Struct("<32sI")

def records(first, count):
    return [ROW.pack(hashlib.sha256(struct.pack("<Q", i)).digest(), 25_000 + i % 40_019)
            for i in range(first, first + count)]

def publish(dir_, data):
    h = hashlib.sha256(data).hexdigest()
    path = dir_ / h
    if path.exists():
        assert path.read_bytes() == data
    else:
        with path.open("xb") as out:
            out.write(data)
            out.flush()
            os.fsync(out.fileno())
    return bytes.fromhex(h)

def roundtrip(dir_, entries, width):
    refs = []
    for i in range(0, len(entries), width):
        batch = entries[i:i+width]
        refs.append(publish(dir_, struct.pack("<4sI", b"ZPTL", len(batch)) + b"".join(batch)))
    root = publish(dir_, struct.pack("<4sI", b"ZPTI", len(entries)) + b"".join(refs))
    index = (dir_ / root.hex()).read_bytes()
    m, n = struct.unpack_from("<4sI", index)
    assert m == b"ZPTI" and n == len(entries) and hashlib.sha256(index).digest() == root
    assert len(index) == 8 + ((n + width - 1) // width) * 32
    got = []
    for i in range(8, len(index), 32):
        d = index[i:i+32]
        leaf = (dir_ / d.hex()).read_bytes()
        assert hashlib.sha256(leaf).digest() == d
        m, size = struct.unpack_from("<4sI", leaf)
        assert m == b"ZPTL" and 0 < size <= width and len(leaf) == 8 + size * ROW.size
        got.extend(leaf[k:k+ROW.size] for k in range(8, len(leaf), ROW.size))
    assert entries == got

def measure(dir_):
    files = list(dir_.iterdir())
    sizes = [p.stat() for p in files]
    return {"files": len(sizes), "logical": sum(x.st_size for x in sizes),
            "allocated": sum(x.st_blocks * 512 for x in sizes)}

def histories(base, lane):
    if lane == "point-edits":
        work = list(base)
        for step in range(1, 5):
            work[(step * 5003) % len(base)] = records(500_000 + step, 1)[0]
            yield list(work)
    else:
        extra = int(lane.split("-")[-1])
        for step in range(1, 4):
            yield records(700_000 + step * (extra+1), extra) + base

def main():
    n = 32768
    base = records(0, n)
    with tempfile.TemporaryDirectory(prefix="page-width-model-") as t:
        for lane in ("single", "point-edits", "prefix-1", "prefix-1023", "prefix-1024"):
            for width in (1024, 1023):
                out = Path(t) / f"{lane}-{width}"
                out.mkdir()
                roundtrip(out, base, width)
                initial = measure(out)
                if lane != "single":
                    for v in histories(base, lane):
                        roundtrip(out, v, width)
                print(json.dumps({"lane": lane, "width": width,
                                  "base": initial, "retained": measure(out)}, sort_keys=True))

if __name__ == "__main__":
    main()
