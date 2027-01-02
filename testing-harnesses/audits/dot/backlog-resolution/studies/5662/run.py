from pathlib import Path
import subprocess,os,sys,re,time,statistics
out=Path(sys.argv[1]);stock,candidate=map(Path,sys.argv[2:4]);vals={}
for i,arm in enumerate(['stock','candidate','candidate','stock','candidate','stock','stock','candidate']):
 exe=stock if arm=='stock' else candidate;dst=out/f'arm-{i}.txt';st=time.monotonic_ns()
 with dst.open('wb') as f:
  p=subprocess.Popen([str(exe),'-test.v','-test.run','^TestRareTypePlan5658$','-test.timeout','15m'],stdout=f,stderr=subprocess.STDOUT)
  _,status,u=os.wait4(p.pid,0);p.returncode=os.waitstatus_to_exitcode(status)
 b=dst.read_text();assert p.returncode==0,b
 m=re.search(r'actual queries16 coldNs(\d+) warmNs(\d+)/(\d+) meetStats(\d+)/(\d+)/(\d+) exact',b);assert m,b
 cold,w1,w2,ma,mb,mc=map(int,m.groups());assert (ma,mb,mc)==(16,16,16)
 vals.setdefault(arm,[]).append((cold,w1,w2,u.ru_maxrss));print('arm',arm,'coldNs',cold,'warmNs',w1,w2,'rssKiB',u.ru_maxrss,'wallNs',time.monotonic_ns()-st,flush=True)
for arm,v in vals.items():print('summary',arm,'coldMedian',statistics.median(x[0]for x in v),'warmMedian',statistics.median(y for x in v for y in x[1:3]),'rssMedian',statistics.median(x[3]for x in v))
