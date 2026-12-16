#!/usr/bin/env python3
"""DF112 authentic downloaded revisions (lab only; nothing downloaded is executed or opened by SQLite).
Usage: fetch112.py DATA FAMILY  ->  DATA/raw/FAMILY/vN.* and DATA/FAMILY.tsv (key, vi, vN, sha256, size, path).
Families (labels: dev d-*, held-out h-*):
  d-sq-proj : PROJ proj.db from pyproj manylinux cp312 x86_64 wheels (PyPI), 3.6.1..3.7.2.
  d-sq-mend : mendeleev elements.db (PyPI wheels), 0.15.0..1.4.0 (distinct versions only).
  h-sq-qgis : QGIS srs-template.db + qgis.db from Debian qgis-providers-common/qgis-common (snapshot.debian.org).
  h-sq-repo : CentOS 7 base repodata primary.sqlite (vault.centos.org), 7.3..7.9 point releases (bz2, decompressed).
"""
import bz2, hashlib, io, json, os, re, subprocess, sys, tarfile, tempfile, urllib.request, zipfile
UA = {'User-Agent': 'zeros3-lab'}
def get(u, t=600):
    with urllib.request.urlopen(urllib.request.Request(u, headers=UA), timeout=t) as r: return r.read()
def record(out, key, v, p):
    b = open(p, 'rb').read(); out.append((key, v, f'v{v}', hashlib.sha256(b).hexdigest(), len(b), os.path.abspath(p))); print(key, v, len(b), flush=True)
def wheel_member(pkg, versions, pick, member, rd, out, key, ext):
    meta = json.loads(get(f'https://pypi.org/pypi/{pkg}/json'))
    last = None; vi = 0
    for v in versions:
        fs = [f for f in meta['releases'].get(v, []) if pick(f['filename'])]
        if not fs: print('skip', pkg, v); continue
        f = sorted(fs, key=lambda f: f['filename'])[0]
        wb = get(f['url']); assert hashlib.sha256(wb).hexdigest() == f['digests']['sha256']
        z = zipfile.ZipFile(io.BytesIO(wb)); name = [n for n in z.namelist() if n.endswith(member)]
        if len(name) != 1: print('skip', v, name); continue
        b = z.read(name[0])
        if b == last: print('same', v); continue
        last = b
        p = os.path.join(rd, f'v{vi}.{ext}'); open(p, 'wb').write(b); record(out, key, vi, p); vi += 1
        print('  from', f['filename'], name[0])
def deb_members(src, binpkg, versions, members, rd, out):
    last = {}; vi = {}
    for v in versions:
        r = json.loads(get(f'https://snapshot.debian.org/mr/package/{src}/{v}/binfiles/{binpkg}/{v}'))
        h = r['result'][0]['hash']
        with tempfile.TemporaryDirectory() as td:
            deb = os.path.join(td, 'p.deb'); open(deb, 'wb').write(get(f'https://snapshot.debian.org/file/{h}'))
            data = subprocess.run(['dpkg-deb', '--fsys-tarfile', deb], check=True, capture_output=True).stdout
        tf = tarfile.open(fileobj=io.BytesIO(data))
        for m in tf.getmembers():
            for key, suffix in members.items():
                if m.name.endswith(suffix):
                    b = tf.extractfile(m).read()
                    if last.get(key) == b: print('same', key, v); continue
                    last[key] = b; i = vi.get(key, 0); vi[key] = i + 1
                    p = os.path.join(rd, f'{key}.v{i}'); open(p, 'wb').write(b); record(out, key, i, p); print('  from', binpkg, v)
def centos_repodata(releases, rd, out):
    vi = 0
    for rel in releases:
        base = f'https://vault.centos.org/{rel}/os/x86_64/repodata/'
        idx = get(base + 'repomd.xml').decode()
        m = re.search(r'<data type="primary_db">.*?<location href="repodata/([^"]+)"', idx, re.S)
        b = bz2.decompress(get(base + m.group(1)))
        p = os.path.join(rd, f'v{vi}.sqlite'); open(p, 'wb').write(b); record(out, 'primary.sqlite', vi, p); vi += 1
        print('  from', rel, m.group(1))
FAM = {
  'd-sq-proj': lambda rd, out: wheel_member('pyproj', ['3.6.1', '3.7.0', '3.7.1', '3.7.2'],
        lambda fn: 'manylinux' in fn and 'x86_64' in fn and 'cp312-cp312' in fn, 'proj/proj.db', rd, out, 'proj.db', 'sqlite'),
  'd-sq-mend': lambda rd, out: wheel_member('mendeleev', ['0.15.0', '0.16.0', '0.17.0', '0.18.0', '0.19.0', '0.20.0', '1.0.0', '1.1.0', '1.4.0'],
        lambda fn: fn.endswith('.whl'), 'elements.db', rd, out, 'elements.db', 'sqlite'),
  'h-sq-qgis': lambda rd, out: [deb_members('qgis', b, ['3.34.15+dfsg-1', '3.40.4+dfsg-1', '3.40.10+dfsg-1', '3.40.15+dfsg-1', '3.44.8+dfsg-1', '3.44.16+dfsg-1'],
        m, rd, out) for b, m in (('qgis-providers-common', {'srs.db': 'srs-template.db'}), ('qgis-common', {'qgis.db': 'resources/qgis.db'}))],
  'h-sq-repo': lambda rd, out: centos_repodata(['7.3.1611', '7.4.1708', '7.5.1804', '7.6.1810', '7.7.1908', '7.8.2003', '7.9.2009'], rd, out),
}
def main():
    data, fam = sys.argv[1], sys.argv[2]
    rd = os.path.join(data, 'raw', fam); os.makedirs(rd, exist_ok=True); out = []
    FAM[fam](rd, out)
    with open(os.path.join(data, fam + '.tsv'), 'w') as f:
        for r in out: f.write('\t'.join(map(str, r)) + '\n')
main()
