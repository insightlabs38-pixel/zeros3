import os,subprocess,sys,re,time
from pathlib import Path
out=Path(sys.argv[1]);candidate=Path(sys.argv[2])
for profile,src,rows,terms,limit,want in (('small','/tmp/zs-rdf5651/sample.nq',118337,169870,'128MiB','20cca4561905ec87059dc5badceb4124c1e43b601c56234900efbfbdd3fc1edd'),('large','/tmp/zs-rdf5660/sample.nq',473348,560824,'256MiB','36106ebe1d433771b3a5c592073e6a66ba9debdb541c0be40ec2ccbd8802e24c')):
 expect=None
 for i,(arm,exe,mode) in enumerate([('stock',candidate,'stock'),('candidate',candidate,'candidate'),('candidate',candidate,'candidate'),('stock',candidate,'stock')]):
  dst=out/f'{profile}-arm-{i}.txt';env=os.environ.copy();env.update(GOMEMLIMIT=limit,ZS_RDF5677_MODE=mode,ZS_RDF5677_SOURCE=src,ZS_RDF5677_ROWS=str(rows),ZS_RDF5677_TERMS=str(terms));st=time.monotonic_ns()
  with dst.open('wb') as f:
   p=subprocess.Popen([str(exe),'-test.v','-test.run','^TestRDFBulkActual5677$','-test.timeout','20m'],env=env,stdout=f,stderr=subprocess.STDOUT);_,status,u=os.wait4(p.pid,0);p.returncode=os.waitstatus_to_exitcode(status)
  b=dst.read_text();assert p.returncode==0,b
  m=re.search(r'digest=([0-9a-f]{64}) note=(".*?") rows=(\d+) terms=(\d+)',b);assert m,b
  identity=m.groups()
  assert identity[0]==want,(identity,want)
  if expect is None:expect=identity
  else:assert identity==expect,(identity,expect)
  print('profile',profile,'arm',arm,'limit',limit,'wallNs',time.monotonic_ns()-st,'peakRSSKiB',u.ru_maxrss,next(l.strip() for l in b.splitlines()if 'actual mode=' in l),flush=True)
