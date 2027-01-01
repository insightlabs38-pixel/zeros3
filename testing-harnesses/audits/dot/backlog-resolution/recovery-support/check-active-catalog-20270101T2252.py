#!/usr/bin/env python3
"""Validate or construct an active source catalog without executing any runner."""
import argparse,hashlib,json,pathlib,re
P=pathlib.Path(__file__).resolve().parents[1]
p=argparse.ArgumentParser();p.add_argument('catalog');p.add_argument('--output');p.add_argument('--check-only',action='store_true');p.add_argument('--structure-only',action='store_true');a=p.parse_args()
m=json.loads((P/a.catalog).read_text())
def record(path):
 b=(P/path).read_bytes();return dict(path=path,bytes=len(b),sha256=hashlib.sha256(b).hexdigest(),git=hashlib.sha1(b'blob '+str(len(b)).encode()+b'\0'+b).hexdigest())
files={f['path']:f for f in m['files']};active=m['active_studies'];assert len(set(active))==len(active)
runners=[];need=set()
for i in active:
 candidates=[k for k in files if re.fullmatch(rf'recovery-support/run-{i}-[a-z0-9-]+\.sh',k)]
 if len(candidates)!=1:raise ValueError(f'active study {i} has {len(candidates)} runners')
 runners.append(pathlib.Path(candidates[0]).name);need.add(candidates[0]);pre=f'studies/{i}/out/inputs-preflight.sha256';need.add(pre)
 if a.structure_only:continue
 for line in (P/pre).read_text().splitlines():
  sha,rel=line.split('  ',1)
  if not re.fullmatch('[0-9a-f]{64}',sha):raise ValueError(f'invalid input pin {i}')
  got=record(rel)
  if got['sha256']!=sha:raise ValueError(f'input mismatch for {i}: {rel}')
  need.add(rel)
 # Native references can depend on actual published output from another study.
 # These are validated by the runner, not inferred from a completion count.
if a.output:
 for rel in sorted(need):files[rel]=record(rel)
 # RESULT documents in source catalogs were mutable human notes. They are
 # already published independently and are not prerequisites of a runner.
 files={k:v for k,v in files.items()if not k.endswith('/RESULT.md') or k in need}
 m['files']=sorted(files.values(),key=lambda x:x['path']);m['runners']=runners
 (P/a.output).write_text(json.dumps(m,indent=2)+'\n')
else:
 if m['runners']!=runners:raise ValueError('active study and runner lists differ')
 for rel in need:
  if rel not in files:raise ValueError('missing pinned input '+rel)
if a.structure_only:
 print('validated active-to-runner mapping',len(active));raise SystemExit(0)
bad=[]
for k,v in files.items():
 try:
  if record(k)!=v:bad.append(k)
 except FileNotFoundError:bad.append(k+' (missing)')
if bad:raise ValueError('catalog differs: '+', '.join(bad[:30]))
print(f'validated {len(active)} active studies, {len(runners)} runners, {len(files)} exact files and all direct preflight inputs')
for i,r in zip(active,runners):print(i,r)
