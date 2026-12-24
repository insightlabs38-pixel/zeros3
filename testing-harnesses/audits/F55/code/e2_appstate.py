#!/usr/bin/env python3
"""E2 builder: an application-state history on a disk image, changed in place as a guest would change it, without
mounting or booting anything (debugfs on the image's own ext4 root partition, and direct page writes).
usage: e2_appstate.py BASE.raw OUTDIR SEED STEPS [FORK_AT FORK_STEPS]
Writes OUTDIR/s00.raw .. sNN.raw (sparse copies), sNN.qcow2 (the qcow2 overlay of sNN over s(NN-1): qemu-img's
safe rebase keeps the clusters that differ, the incremental image export), fork chain fNN.* branching after step FORK_AT, the dense
control dNN.* (random incompressible 4 KiB writes, no reuse), and OUTDIR/manifest.json with SHA-256 of every raw.
Each step: SQLite transactions whose changed 4 KiB pages are written in place over the database file's blocks (small
changing regions), log lines appended into a preallocated log file (sequential), and every second step new files
written and old ones removed through debugfs (allocation churn)."""
import hashlib, json, os, random, shutil, sqlite3, struct, subprocess, sys, tempfile

BASE, OUT, SEED, STEPS = sys.argv[1], sys.argv[2], int(sys.argv[3]), int(sys.argv[4])
FORK_AT = int(sys.argv[5]) if len(sys.argv) > 5 else 0
FORK_STEPS = int(sys.argv[6]) if len(sys.argv) > 6 else 0
os.makedirs(OUT, exist_ok=True)
PAGE = 4096
WORDS = ("order item customer status shipped pending invoice region total discount warehouse note address "
         "carrier tracking refund priority account balance ledger entry batch audit").split()

def root_offset(img):
    with open(img, 'rb') as f:
        f.seek(512); h = f.read(92)
        assert h[:8] == b'EFI PART'
        lba, n, sz = struct.unpack('<QII', h[72:88])
        f.seek(lba * 512)
        best = None
        for _ in range(n):
            e = f.read(sz)
            if e[:16] == b'\0' * 16: continue
            first, last = struct.unpack('<QQ', e[32:48])
            if best is None or last - first > best[1] - best[0]: best = (first, last)
    return best[0] * 512

def debugfs(img, off, cmds):
    with tempfile.NamedTemporaryFile('w', delete=False) as t:
        t.write('\n'.join(cmds) + '\n')
    r = subprocess.run(['debugfs', '-w', '-f', t.name, f'{img}?offset={off}'], capture_output=True, text=True)
    os.remove(t.name)
    if r.returncode != 0:
        raise RuntimeError(r.stderr)
    return r.stdout + r.stderr

def blocks(img, off, path):
    r = subprocess.run(['debugfs', '-R', f'blocks {path}', f'{img}?offset={off}'], capture_output=True, text=True, check=True)
    return [int(x) for x in r.stdout.split()]

def text(rng, n):
    b = []
    while sum(map(len, b)) < n:
        b.append(' '.join(rng.choice(WORDS) for _ in range(rng.randint(4, 14))) + '\n')
    return ''.join(b).encode()[:n]

class App:
    def __init__(self, img, work, rng):
        self.img, self.work, self.rng = img, work, rng
        self.off = root_offset(img)
        self.db = os.path.join(work, 'app.db')
        c = sqlite3.connect(self.db); c.execute('PRAGMA page_size=4096'); c.execute('PRAGMA journal_mode=DELETE')
        c.execute('create table orders(id integer primary key, customer int, status text, body text)')
        c.execute('create index orders_customer on orders(customer)')
        c.execute('create table filler(x blob)')
        c.execute('insert into filler values (randomblob(48*1024*1024))')   # preallocate: freed pages stay in the file (with their old bytes)
        c.commit(); c.execute('PRAGMA secure_delete=OFF'); c.execute('delete from filler'); c.commit(); c.close()
        self.log = os.path.join(work, 'app.log')
        open(self.log, 'wb').write(b' ' * (32 << 20))  # preallocated, allocated (not a hole)
        self.logpos = 0
        debugfs(img, self.off, ['mkdir /srv/app', f'write {self.db} /srv/app/app.db', f'write {self.log} /srv/app/app.log', 'mkdir /srv/app/files'])
        self.dbblocks = blocks(img, self.off, '/srv/app/app.db')
        self.logblocks = blocks(img, self.off, '/srv/app/app.log')
        self.prevdb = open(self.db, 'rb').read()
        self.files, self.nfile = [], 0

    def put_pages(self, blks, data, lo, hi):
        """write data[lo:hi] (file offsets, page aligned) over the file's own blocks in the image"""
        with open(self.img, 'r+b') as f:
            for p in range(lo // PAGE, (hi + PAGE - 1) // PAGE):
                f.seek(self.off + blks[p] * PAGE)
                f.write(data[p * PAGE:(p + 1) * PAGE].ljust(PAGE, b'\0'))

    def step(self, k):
        rng = self.rng
        c = sqlite3.connect(self.db)
        for _ in range(rng.randint(60, 140)):
            if rng.random() < 0.7 or not self.nrows():
                c.execute('insert into orders(customer, status, body) values (?,?,?)', (rng.randint(1, 5000), rng.choice(WORDS), text(rng, rng.randint(80, 600)).decode()))
            else:
                c.execute('update orders set status=?, body=? where id=?', (rng.choice(WORDS), text(rng, rng.randint(80, 600)).decode(), rng.randint(1, self.nrows(c))))
            if rng.random() < 0.3: c.commit()
        c.commit(); c.close()
        db = open(self.db, 'rb').read()
        assert len(db) <= len(self.dbblocks) * PAGE, 'database outgrew its preallocated blocks'
        changed = 0
        for p in range(len(db) // PAGE):
            if db[p * PAGE:(p + 1) * PAGE] != self.prevdb[p * PAGE:(p + 1) * PAGE]:
                self.put_pages(self.dbblocks, db, p * PAGE, (p + 1) * PAGE); changed += 1
        self.prevdb = db
        # log: append into the preallocated file, as a write-ahead or service log grows
        lines = text(rng, rng.randint(20000, 120000))
        logdata = bytearray(open(self.log, 'rb').read())
        if self.logpos + len(lines) > len(logdata): self.logpos = 0  # wrap, as a ring log
        logdata[self.logpos:self.logpos + len(lines)] = lines
        open(self.log, 'wb').write(logdata)
        lo = self.logpos // PAGE * PAGE
        self.put_pages(self.logblocks, bytes(logdata), lo, self.logpos + len(lines))
        self.logpos += len(lines)
        # files: every second step new files and removals through the file system
        if k % 2 == 0:
            cmds = []
            for _ in range(rng.randint(10, 40)):
                self.nfile += 1
                p = os.path.join(self.work, 'f.bin')
                n = rng.choice([3000, 9000, 40000, 150000, 600000])
                open(p, 'wb').write(text(rng, n) if rng.random() < 0.7 else rng.randbytes(n))
                name = f'/srv/app/files/f{self.nfile:05d}'
                debugfs(self.img, self.off, [f'write {p} {name}'])
                self.files.append(name)
            for _ in range(min(len(self.files) // 4, rng.randint(0, 12))):
                cmds.append('rm ' + self.files.pop(rng.randrange(len(self.files))))
            if cmds: debugfs(self.img, self.off, cmds)
        return dict(db_pages=changed, log_bytes=len(lines), files=len(self.files))

    def nrows(self, c=None):
        cc = c or sqlite3.connect(self.db)
        n = cc.execute('select max(id) from orders').fetchone()[0] or 0
        if c is None: cc.close()
        return n

def sha(p):
    h = hashlib.sha256()
    with open(p, 'rb') as f:
        while b := f.read(1 << 22): h.update(b)
    return h.hexdigest()

def snap(img, name, prev, man):
    raw = os.path.join(OUT, name + '.raw')
    subprocess.run(['cp', '--sparse=always', img, raw], check=True)
    man[name] = dict(sha256=sha(raw), size=os.path.getsize(raw))
    if prev:
        q = os.path.join(OUT, name + '.qcow2')
        # an overlay of raw over the previous state: safe rebase keeps only the clusters that differ (convert -B writes all)
        subprocess.run(['qemu-img', 'create', '-q', '-f', 'qcow2', '-b', os.path.abspath(raw), '-F', 'raw', q], check=True)
        subprocess.run(['qemu-img', 'rebase', '-b', os.path.abspath(os.path.join(OUT, prev + '.raw')), '-F', 'raw', q], check=True)
        man[name]['overlay_bytes'] = os.path.getsize(q)
        man[name]['base'] = prev

man = {}
work = tempfile.mkdtemp(dir=OUT)
img = os.path.join(work, 'disk.raw')
subprocess.run(['cp', '--sparse=always', BASE, img], check=True)
rng = random.Random(SEED)
app = App(img, work, rng)
snap(img, 's00', None, man)
forkimg = None
for k in range(1, STEPS + 1):
    man['s%02d' % k] = None
    info = app.step(k)
    snap(img, 's%02d' % k, 's%02d' % (k - 1), man); man['s%02d' % k].update(info)
    if k == FORK_AT:
        forkimg = os.path.join(work, 'fork.raw'); subprocess.run(['cp', '--sparse=always', img, forkimg], check=True)
        forkstate = (bytes(app.prevdb), app.logpos)
if forkimg:  # a second branch from the fork point, with other transactions (fork: f01.. over sFORK_AT)
    shutil.copy(app.db, app.db + '.main')
    app.img, app.rng = forkimg, random.Random(SEED + 1000)
    open(app.db, 'wb').write(forkstate[0]); app.prevdb, app.logpos = forkstate
    prev = 's%02d' % FORK_AT
    for k in range(1, FORK_STEPS + 1):
        info = app.step(k + 1)
        snap(forkimg, 'f%02d' % k, prev, man); man['f%02d' % k].update(info); prev = 'f%02d' % k
# dense control: random incompressible 4 KiB writes anywhere in the root file system's range (no reuse)
d = random.Random(SEED + 2000)
prev = 's%02d' % STEPS
size = os.path.getsize(img)
for k in range(1, 4):
    with open(img, 'r+b') as f:
        for _ in range(4096):  # 16 MiB per step
            f.seek(app.off + d.randrange(0, (size - app.off) // PAGE - 1) * PAGE); f.write(d.randbytes(PAGE))
    snap(img, 'd%02d' % k, prev, man); prev = 'd%02d' % k
shutil.rmtree(work)
json.dump(man, open(os.path.join(OUT, 'manifest.json'), 'w'), indent=1)
print(json.dumps({k: (v or {}).get('overlay_bytes') for k, v in man.items()}))
