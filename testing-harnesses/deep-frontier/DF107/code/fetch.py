#!/usr/bin/env python3
"""DF107 corpus fetcher (derived from F34 fetch34.py). Downloads public release artifacts into DATA/raw/<family>/ and
writes DATA/<family>.tsv rows: key, version_index, version, sha256, size, path.  Usage: fetch.py DATA family..."""
import hashlib, json, os, re, sys, urllib.request
def get(u): return json.load(urllib.request.urlopen(u, timeout=120))
def dl(u, p):
    if not os.path.exists(p):
        tmp = p + '.part'
        with urllib.request.urlopen(u, timeout=600) as r, open(tmp, 'wb') as f:
            while True:
                b = r.read(1 << 20)
                if not b: break
                f.write(b)
        os.rename(tmp, p)
    return p
def npm(name, vs):
    d = get('https://registry.npmjs.org/' + name.replace('/', '%2f'))
    return [(v, d['versions'][v]['dist']['tarball']) for v in vs]
def pypi(name, vs, kind):
    out = []
    for v in vs:
        d = get(f'https://pypi.org/pypi/{name}/{v}/json')
        fs = [f for f in d['urls'] if (kind == 'pywheel' and f['packagetype'] == 'bdist_wheel' and f['filename'].endswith('py3-none-any.whl')) or
              (kind == 'wheel' and 'manylinux' in f['filename'] and 'x86_64' in f['filename'] and f['filename'].startswith(name.replace('-', '_')))]
        out.append((v, fs[0]['url']))
    return out
def arch(name, vs):
    return [(v, f'https://archive.archlinux.org/packages/{name[0]}/{name}/{name}-{v}-x86_64.pkg.tar.zst') for v in vs]
def gh(repo, name, vs, ext):
    return [(v, f'https://github.com/{repo}/releases/download/v{v}/{name}-{v}{ext}') for v in vs]
def maven(g, a, vs):
    return [(v, f'https://repo1.maven.org/maven2/{g.replace(".", "/")}/{a}/{v}/{a}-{v}.jar') for v in vs]
FAM = {
 # dev (d-wheel, d-tgz, d-pywheel are F34 dev families, kept for comparison with F34's numbers)
 'd-wheel':   (lambda: pypi('ruff', ['0.9.2', '0.9.3', '0.9.4', '0.9.5'], 'wheel'), 'ruff.whl'),
 'd-pywheel': (lambda: pypi('django', ['6.1.1', '6.1.2', '6.1.3', '6.1.4'], 'pywheel'), 'django.whl'),
 'd-tgz':     (lambda: npm('prettier', ['3.9.8', '3.9.9', '3.9.10', '3.10.0']), 'prettier.tgz'),
 'd-zst':     (lambda: gh('facebook/zstd', 'zstd', ['1.5.4', '1.5.5', '1.5.6', '1.5.7'], '.tar.zst'), 'zstd.tar.zst'),  # archive.archlinux.org reset every download
 # held-out: families not used by F32/F34/DF107 dev; chosen before any DF107 measurement
 'h-wheel':   (lambda: pypi('ty', ['1.1.0', '1.2.0', '1.3.0', '1.4.0'], 'wheel'), 'ty.whl'),
 'h-jar':     (lambda: maven('com.google.guava', 'guava', ['33.3.1-jre', '33.4.0-jre', '33.4.8-jre', '33.5.0-jre']), 'guava.jar'),
 'h-tgz':     (lambda: npm('vite', ['7.1.0', '7.1.5', '7.2.0', '7.2.2']), 'vite.tgz'),
 'h-zst':     (lambda: arch('fd', ['8.7.0-2', '8.7.1-1', '9.0.0-1', '9.0.0-2']), 'fd.pkg.tar.zst'),
}
def main():
    data, fams = sys.argv[1], sys.argv[2:]
    for fam in fams:
        src, key = FAM[fam]
        rd = os.path.join(data, 'raw', fam); os.makedirs(rd, exist_ok=True)
        rows = []
        for i, (v, url) in enumerate(src()):
            p = dl(url, os.path.join(rd, v + '-' + os.path.basename(url.split('?')[0])))
            b = open(p, 'rb').read()
            rows.append((key, i, v, hashlib.sha256(b).hexdigest(), len(b), os.path.abspath(p)))
            print(fam, key, v, len(b), flush=True)
        with open(os.path.join(data, fam + '.tsv'), 'w') as f:
            for r in rows: f.write('\t'.join(map(str, r)) + '\n')
main()
