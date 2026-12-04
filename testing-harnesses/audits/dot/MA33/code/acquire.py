#!/usr/bin/env python3
"""Obtain exact original, public DF0-pinned archive release files."""
from pathlib import Path
import hashlib, json, subprocess, sys

root, part, out = Path(sys.argv[1]), sys.argv[2], Path(sys.argv[3])
names = {'dev':{'curl','lua'}, 'holdout':{'nginx'}}[part]
out.mkdir(parents=True, exist_ok=True)
for row in json.loads(root.read_text()):
    family = row['name']
    if family not in names: continue
    for i, entry in enumerate(row['files'][:2]):
        dst = out / f'{family}.{i}.gz'
        if not dst.exists():
            tmp = dst.with_suffix('.part')
            subprocess.run(['curl','-q','-fLsS','--max-time','60',entry['url'],'-o',str(tmp)], check=True)
            tmp.rename(dst)
        data = dst.read_bytes()
        assert len(data) == entry['bytes'] and hashlib.sha256(data).hexdigest() == entry['sha256'], entry['file']
        print(f"{dst.name}\t{entry['file']}\t{entry['url']}\t{entry['bytes']}\t{entry['sha256']}")
