#!/usr/bin/env python3
"""F38 authentic downloaded revisions (lab only). Usage: fetch38.py DATA FAMILY.
d-sq-auth : PROJ's proj.db (SQLite) from pyproj manylinux cp312 x86_64 wheels, stable releases 3.6.1..3.8.0 (PyPI).
d-pq-auth : open-llm-leaderboard/contents data/train-00000-of-00001.parquet at 6 commits (every 8th of the newest 48).
Held-out entries are added only after FROZEN.md is committed."""
import hashlib, io, json, os, sys, urllib.request, zipfile
UA = {'User-Agent': 'f38-lab'}
def get(u):
    with urllib.request.urlopen(urllib.request.Request(u, headers=UA), timeout=120) as r: return r.read()
def record(out, key, v, p):
    b = open(p, 'rb').read(); out.append((key, v, f'v{v}', hashlib.sha256(b).hexdigest(), len(b), os.path.abspath(p))); print(key, v, len(b), flush=True)
def wheel_member(pkg, versions, pick, member, rd, out, key, ext):
    meta = json.loads(get(f'https://pypi.org/pypi/{pkg}/json'))
    for i, v in enumerate(versions):
        fs = [f for f in meta['releases'][v] if pick(f['filename'])]
        assert fs, (pkg, v)
        f = sorted(fs, key=lambda f: f['filename'])[0]
        wb = get(f['url']); assert hashlib.sha256(wb).hexdigest() == f['digests']['sha256']
        z = zipfile.ZipFile(io.BytesIO(wb)); name = [n for n in z.namelist() if n.endswith(member)]
        assert len(name) == 1, name
        p = os.path.join(rd, f'v{i}.{ext}'); open(p, 'wb').write(z.read(name[0])); record(out, key, i, p)
        print('  from', f['filename'], name[0])
def hf_history(repo, path, commits, rd, out, key, ext):
    for i, c in enumerate(commits):
        p = os.path.join(rd, f'v{i}.{ext}'); open(p, 'wb').write(get(f'https://huggingface.co/datasets/{repo}/resolve/{c}/{path}')); record(out, key, i, p)
def hf_commits(repo, every, n):
    cs = json.loads(get(f'https://huggingface.co/api/datasets/{repo}/commits/main'))
    sel = [c['id'] for c in cs[::every]][:n]
    return list(reversed(sel))  # oldest first
FAM = {
  'd-sq-auth': lambda rd, out: wheel_member('pyproj', ['3.6.1', '3.7.0', '3.7.1', '3.7.2', '3.8.0'],
        lambda fn: 'manylinux' in fn and 'x86_64' in fn and ('cp312-cp312' in fn), 'proj/proj.db', rd, out, 'proj.db', 'sqlite'),
  'd-pq-auth': lambda rd, out: hf_history('open-llm-leaderboard/contents', 'data/train-00000-of-00001.parquet',
        hf_commits('open-llm-leaderboard/contents', 8, 6), rd, out, 'contents.parquet', 'parquet'),
  # held-out (frozen in FROZEN.md before fetching)
  'h-sq-auth': lambda rd, out: wheel_member('mendeleev', ['1.0.0', '1.1.0', '1.2.0', '1.3.0', '1.4.0'],
        lambda fn: fn.endswith('.whl'), 'elements.db', rd, out, 'elements.db', 'sqlite'),
}
def main():
    data, fam = sys.argv[1], sys.argv[2]
    rd = os.path.join(data, 'raw', fam); os.makedirs(rd, exist_ok=True); out = []
    FAM[fam](rd, out)
    with open(os.path.join(data, fam + '.tsv'), 'w') as f:
        for r in out: f.write('\t'.join(map(str, r)) + '\n')
main()
