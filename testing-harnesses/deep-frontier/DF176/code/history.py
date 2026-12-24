#!/usr/bin/env python3
"""Builds a disk history that qemu wrote: an ext4 file system changed by real releases of a package (or a SQLite
database that grows and is updated), as one qcow2 file with internal snapshots and as a chain of overlays.

  history.py OUT ext4 SIZE_MB DIR1 DIR2 ...    each DIR is the tree of one release; they replace each other in /pkg
  history.py OUT sqlite SIZE_MB STEPS SEED     rows inserted and updated between states

Writes OUT/stateN.raw (what the guest sees), OUT/disk.qcow2 (snapshots s1..), OUT/layer1.qcow2 .. (overlays)."""
import os, random, sqlite3, subprocess, sys, shutil
out, kind, mb = sys.argv[1], sys.argv[2], int(sys.argv[3])
os.makedirs(out, exist_ok=True); os.chdir(out)
def run(*a, **k): return subprocess.run(a, check=True, stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL, **k)
def debugfs(img, cmds): run("debugfs", "-w", "-f", "/dev/stdin", img, input="\n".join(cmds).encode())
def tree(root):
    for d, ds, fs in os.walk(root):
        ds.sort()
        yield os.path.relpath(d, root), sorted(f for f in fs if os.path.isfile(os.path.join(d, f)) and not os.path.islink(os.path.join(d, f)))
states = []
if kind == "ext4":
    dirs = [os.path.abspath(d) if os.path.isabs(d) else d for d in sys.argv[4:]]
    run("mke2fs", "-q", "-t", "ext4", "-U", "11111111-2222-3333-4444-555555555555", "-E", "hash_seed=11111111-2222-3333-4444-555555555555", "-d", dirs[0], "s.raw", f"{mb}M")
    shutil.copyfile("s.raw", "state1.raw"); states.append("state1.raw")
    for i in range(1, len(dirs)):
        old = {os.path.join(d, f) for d, fs in tree(dirs[i-1]) for f in fs}; new = {os.path.join(d, f) for d, fs in tree(dirs[i]) for f in fs}
        cmds = [f'mkdir "{d}"' for d, _ in tree(dirs[i]) if d != "." and not os.path.isdir(os.path.join(dirs[i-1], d))]
        cmds += [f'rm "{f}"' for f in sorted(old - new)]
        for f in sorted(new):
            a, b = os.path.join(dirs[i-1], f), os.path.join(dirs[i], f)
            if f in old:
                if open(a, "rb").read() == open(b, "rb").read(): continue
                cmds.append(f'rm "{f}"')
            cmds.append(f'write "{b}" "{f}"')
        debugfs("s.raw", cmds); shutil.copyfile("s.raw", f"state{i+1}.raw"); states.append(f"state{i+1}.raw")
else:
    steps, rng = int(sys.argv[4]), random.Random(int(sys.argv[5]))
    if os.path.exists("db"): os.remove("db")
    db = sqlite3.connect("db"); db.execute("pragma page_size=4096"); db.execute("pragma journal_mode=delete")
    db.execute("create table t(id integer primary key, k text, v text, n integer)"); db.execute("create index i on t(k)")
    words = [bytes(rng.choices(b"abcdefghijklmnopqrstuvwxyz", k=rng.randint(3, 10))).decode() for _ in range(5000)]
    n = 0
    def row(): return rng.choice(words) + str(rng.randrange(1 << 30)), " ".join(rng.choices(words, k=20)), rng.randrange(1 << 40)
    for s in range(steps):
        add = 200000 if s == 0 else 3000
        db.executemany("insert into t(k,v,n) values(?,?,?)", (row() for _ in range(add)))
        if s: db.executemany("update t set n=n+1, v=? where id=?", ((row()[1], rng.randrange(1, n)) for _ in range(1500)))
        n += add; db.commit()
        b = open("db", "rb").read(); assert len(b) <= mb << 20
        with open(f"state{s+1}.raw", "wb") as f: f.write(b); f.truncate(mb << 20)
        states.append(f"state{s+1}.raw")
    db.close(); os.remove("db")
# qemu writes the changed blocks, in the order of the disk.
def changed(a, b):
    A, B = open(a, "rb"), open(b, "rb"); off = 0; runs = []
    while True:
        x, y = A.read(1 << 20), B.read(1 << 20)
        if not y: return runs
        if x != y:
            for o in range(0, len(y), 4096):
                if x[o:o+4096] != y[o:o+4096]:
                    if runs and runs[-1][0] + runs[-1][1] == off + o: runs[-1][1] += 4096
                    else: runs.append([off + o, 4096])
        off += len(y)
def apply(img, src, runs):
    with open(src, "rb") as f:
        for i in range(0, len(runs), 200):
            args = []
            for j, (o, n) in enumerate(runs[i:i+200]):
                f.seek(o); open(f"p{j}", "wb").write(f.read(n)); args += ["-c", f"write -q -s p{j} {o} {n}"]
            run("qemu-io", "-f", "qcow2", *args, img)
    for j in range(200):
        if os.path.exists(f"p{j}"): os.remove(f"p{j}")
run("qemu-img", "convert", "-f", "raw", "-O", "qcow2", states[0], "disk.qcow2"); shutil.copyfile("disk.qcow2", "layer1.qcow2")
run("qemu-img", "snapshot", "-c", "s1", "disk.qcow2")
import time
for i in range(1, len(states)):
    r = changed(states[i-1], states[i]); print(f"state {i+1}: {sum(n for _, n in r)/1e6:.1f} MB changed in {len(r)} runs", flush=True)
    apply("disk.qcow2", states[i], r); time.sleep(1.1); run("qemu-img", "snapshot", "-c", f"s{i+1}", "disk.qcow2")
    run("qemu-img", "create", "-f", "qcow2", "-b", f"layer{i}.qcow2", "-F", "qcow2", f"layer{i+1}.qcow2"); apply(f"layer{i+1}.qcow2", states[i], r)
if os.path.exists("s.raw"): os.remove("s.raw")
