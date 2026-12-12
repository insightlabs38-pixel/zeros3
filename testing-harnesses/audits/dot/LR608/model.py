"""Exact raw pack and staging admissions model; does no I/O besides CSV."""
import csv
import sys

M = 1 << 20
RECORD = 44
INDEX = 52
WIRE_RECORD = 16  # verified native v2 output; planner still charges RECORD
FIXED = 80
WINDOW = 64


def plan(rows, target):
    out, current, size = [], [], 0
    for n in rows:
        current.append(n)
        size += n + RECORD
        if size >= target:
            out.append(current)
            current, size = [], 0
    if current:
        if size >= target // 8 or not out:
            out.append(current)
        else:
            out[-1].extend(current)
    return out


def windows(rows):
    cursor = 0
    while cursor < len(rows):
        lo = cursor
        size = 0
        while cursor < len(rows) and cursor-lo < WINDOW and (
            cursor == lo or size+rows[cursor] <= 8*M
        ):
            size += rows[cursor]
            cursor += 1
        yield rows[lo:cursor]


def take(rows,target):
    packs = plan(rows,target)
    serial = borrowed_parallel = short_parallel = serialized_scratch = 0
    for pack in packs:
        if len(pack) < 2*WINDOW:
            serial += sum(pack)
            serialized_scratch += sum(n for n in pack if 16<<10 <= n <= 256<<10)
            continue
        for w in windows(pack):
            if sum(w)+RECORD*len(w)>=M:
                borrowed_parallel += sum(w)
            else:
                short_parallel += sum(w)
    assert sum(rows) == serial+borrowed_parallel+short_parallel
    return (len(packs),sum(rows)+len(rows)*(WIRE_RECORD+INDEX)+len(packs)*FIXED,serial,
            borrowed_parallel,short_parallel,serialized_scratch)


if __name__ == "__main__":
    layouts = {
        'short': (8,), 'fixed': (64,), 'mixed': (8,32,64,128,256), 'wide': (256,),
        'mostly-medium': (32,32,32,32,64,64,128),
        'rare-wide': (8,8,16,16,32,32,256),
    }
    out = csv.writer(sys.stdout, lineterminator="\n")
    out.writerow("layout target_mib packs expected_pack_bytes serial_payload borrowed_parallel_payload short_parallel_payload serial_scratch_eligible_payload".split())
    for shape, sizes in layouts.items():
        rows = [sizes[i % len(sizes)] << 10 for i in range(768) if i % 4 != 0]
        for target in (4,8,12,16,24,32,64,192):
            out.writerow((shape,target,*take(rows,target*M)))
