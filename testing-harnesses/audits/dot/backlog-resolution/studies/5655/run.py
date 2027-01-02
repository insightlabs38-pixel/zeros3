from pathlib import Path
import subprocess,sys,os,time,hashlib,tempfile,shutil
root=Path(sys.argv[1]);src=Path(sys.argv[2]);baseline,band=map(Path,sys.argv[3:5]);expected={}
def sha(p):
 h=hashlib.sha256()
 with p.open('rb') as f:
  for b in iter(lambda:f.read(1<<20),b''):h.update(b)
 return h.hexdigest()
for budget in (8388608,33554432):
 for arm in ('stock','band','band','stock'):
  d=Path(tempfile.mkdtemp(prefix='rdf5655-',dir=root));exe=baseline if arm=='stock' else band
  try:
   st=time.monotonic_ns()
   with (d/'stdout').open('wb') as out:
    p=subprocess.Popen([str(exe),str(src),str(d),str(budget)],stdout=out,stderr=subprocess.STDOUT);_,status,usage=os.wait4(p.pid,0);p.returncode=os.waitstatus_to_exitcode(status)
   assert p.returncode==0,(d/'stdout').read_text();elapsed=time.monotonic_ns()-st
   pair=(sha(d/'enc-keys'),sha(d/'enc-ids'))
   if budget in expected:assert expected[budget]==pair
   else:expected[budget]=pair
   print('arm',arm,'budget',budget,'wallNs',elapsed,'childMaxRSSKiB',usage.ru_maxrss,'outputs',pair,(d/'stdout').read_text().strip(),flush=True)
  finally:shutil.rmtree(d)
assert len(set(expected.values()))==1
