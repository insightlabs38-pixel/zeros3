#!/usr/bin/env python3
"""Held-out corpus: npm package tarballs, checked against the registry's sha512 integrity, unpacked (data only)."""
import json, urllib.request, hashlib, base64, tarfile, os, io, sys
want = {'typescript': ['5.0.4', '5.1.6', '5.2.2', '5.3.3', '5.4.5', '5.5.4', '5.6.3', '5.7.3', '5.8.3', '5.9.3'],
        '@esbuild/linux-x64': ['0.19.12', '0.20.2', '0.21.5', '0.22.0', '0.23.1', '0.24.2', '0.25.12']}
log = open('fetch.log', 'w')
for pkg, vers in want.items():
    meta = json.load(urllib.request.urlopen('https://registry.npmjs.org/' + pkg.replace('/', '%2f')))
    for v in vers:
        d = meta['versions'][v]['dist']
        data = urllib.request.urlopen(d['tarball']).read()
        alg, b64 = d['integrity'].split('-', 1)
        assert alg == 'sha512' and hashlib.sha512(data).digest() == base64.b64decode(b64), (pkg, v)
        name = pkg.replace('/', '_').lstrip('@')
        out = f'trees/{name}-{v}'
        os.makedirs(out, exist_ok=True)
        with tarfile.open(fileobj=io.BytesIO(data)) as t:
            for m in t.getmembers():
                assert not m.name.startswith('/') and '..' not in m.name and (m.isfile() or m.isdir()), m.name
            t.extractall(out, filter='data')
        log.write(f'{pkg} {v} {d["tarball"]} {d["integrity"]} {len(data)}\n')
        print(pkg, v, len(data), flush=True)
