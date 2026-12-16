#!/usr/bin/env python3
"""Offline, read-only audit recovery planning against a pinned GitHub subtree."""
import argparse, hashlib, json, re, sys
from pathlib import Path, PurePosixPath

parser=argparse.ArgumentParser(description=__doc__)
parser.add_argument('manifest',type=Path)
parser.add_argument('destination',type=Path)
parser.add_argument('--stage',action='append',default=[])
parser.add_argument('--summary',action='store_true')
a=parser.parse_args()
d=json.loads(a.manifest.read_text())
if d['schema']!=1 or not re.fullmatch(r'[0-9a-f]{40}',d['snapshot']):
    raise ValueError('invalid pinned recovery snapshot')
known={s['name'] for s in d['stages']}
if not set(a.stage)<=known:
    raise ValueError('unknown stage')
total=0
damaged=False
out={'snapshot':d['snapshot'],'owner':d['owner'],'engine':d['engine'],'stages':[]}
for s in d['stages']:
    stage=s['name']
    if a.stage and stage not in a.stage:
        continue
    if not re.fullmatch(r'(ma|lr)[1-9][0-9]*',stage):raise ValueError('invalid stage')
    fail=[]
    for f in s['files']:
        rel=PurePosixPath(f['path'])
        if len(rel.parts)<2 or rel.parts[0]!=stage or '..' in rel.parts or not re.fullmatch(r'[A-Za-z0-9/_\.-]+',f['path']):
            raise ValueError('invalid relative path')
        if not re.fullmatch(r'[0-9a-f]{40}',f['blob']) or not isinstance(f['size'],int) or f['size']<0:
            raise ValueError('invalid Git blob identity')
        total+=1
        p=a.destination
        reason=''
        for part in rel.parts:
            p=p/part
            if p.is_symlink():
                reason='symlink';break
        if not reason:
            if not p.exists():
                reason='missing'
            elif not p.is_file():
                reason='not_file'
            elif p.stat().st_size!=f['size']:
                reason='size_conflict'
            else:
                b=p.read_bytes()
                sha=hashlib.sha1(f'blob {len(b)}\0'.encode()+b).hexdigest()
                if sha!=f['blob']:reason='digest_conflict'
        if reason:
            fail.append({**f,'reason':reason,'remote':d['root']+f['path']})
            damaged|=reason!='missing'
    stage_state=s.get('state','sealed' if s['qualified'] else 'staged')
    complete={'sealed':'keep_receipts','staged':'resume_unfinished_only','evidence':'keep_evidence_only'}
    if stage_state not in complete or s['qualified']!=(stage_state=='sealed'):
        raise ValueError('inconsistent stage state')
    row={'stage':stage,'total':len(s['files']),'missing':sum(f['reason']=='missing' for f in fail),
         'conflicts':sum(f['reason']!='missing' for f in fail),'sealed_in_snapshot':s['qualified'],
         'state':'fetch_exact_blobs' if fail else complete[stage_state]}
    if not a.summary: row['fetch']=fail
    out['stages'].append(row)
out['files']=total
print(json.dumps(out,indent=2))
if damaged:sys.exit(2)
