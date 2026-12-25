"""Receipts only: never infer full-suite coverage or elapsed runtime from partial timings."""
import argparse,csv,hashlib,re,statistics
from pathlib import Path
a=argparse.ArgumentParser()
a.add_argument('workspace',type=Path); a.add_argument('out',type=Path)
args=a.parse_args(); root=args.workspace; out=args.out
rx=re.compile(r'^--- PASS: (\S+) \(([\d.]+)s\)\s*$',re.M)
def sha(p):return hashlib.sha256(p.read_bytes()).hexdigest()
def read_exit(p):return p.read_text().strip() if p.is_file() else 'missing'
rows=[]; scopes=[]
for d in sorted(root.iterdir()):
 if not d.is_dir():continue
 q=d/'qual.txt';r=d/'race.txt'; s=d/'qualify.sh'
 if not all(x.is_file() for x in [q,r,s]):continue
 if read_exit(d/'qual.exit')!='0' or read_exit(d/'race.exit')!='0':continue
 qt=q.read_text(errors='replace');rt=r.read_text(errors='replace')
 if not re.search(r'^PASS\s*$',qt,re.M) or not re.search(r'^PASS\s*$',rt,re.M):continue
 m=dict(rx.findall(qt)); n=dict(rx.findall(rt))
 if len(m)!=len(rx.findall(qt)) or len(n)!=len(rx.findall(rt)):continue
 script=s.read_text(); race_lines=[x for x in script.splitlines() if '-test.run' in x and ('CORRECTNESS_ONLY' in x or 'GOGC=55' in x or 'race' in x.lower())]
 correctness_mode='explicit-race-correctness-only' if 'RACE_CORRECTNESS_ONLY' in script else 'no-explicit-skip-marker;test-body-unreviewed'
 rep=d/'replay.txt'; engine='unknown'
 if rep.is_file():
  for line in rep.read_text().splitlines():
   if re.fullmatch(r'[0-9a-f]{40}',line):engine=line;break
 scopes.append([d.name,engine,len(m),len(n),len(m.keys()&n.keys()),correctness_mode,sha(q),sha(r),sha(s)])
 for name in sorted(m.keys()&n.keys()):
  ns,rs=float(m[name]),float(n[name])
  rows.append([d.name,engine,name,ns,rs,correctness_mode,rs/ns if ns>=.05 else 'unreliable-under-0.05s'])
out.mkdir(exist_ok=True)
for f,header,data in [('runs.tsv',['unit','replay_engine_blob','ordinary_passed_named','race_passed_named','intersection','race_mode','ordinary_receipt_sha256','race_receipt_sha256','qualifier_sha256'],scopes),('named-tests.tsv',['unit','replay_engine_blob','name','ordinary_reported_seconds','race_reported_seconds','race_mode','descriptive_ratio_not_comparable_when_work_differs'],rows)]:
 with (out/f).open('w') as s: w=csv.writer(s,delimiter='\t');w.writerow(header);w.writerows(data)
print('successful paired receipt directories',len(scopes),'matched top-level name receipts',len(rows))
print('exact replay blob named in receipt',sum(x[1]!='unknown' for x in scopes))
print('explicit correctness-only',sum(x[5]=='explicit-race-correctness-only' for x in scopes))
for mode in sorted({r[5] for r in rows}):
 a=[r for r in rows if r[5]==mode];print(mode,len(a),'ordinary sum',round(sum(x[3] for x in a),2),'race sum',round(sum(x[4] for x in a),2),'max race',round(max(x[4] for x in a),2))
