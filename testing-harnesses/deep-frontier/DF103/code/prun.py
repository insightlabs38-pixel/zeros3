# prun.py LABEL BIN PROD TEST [ENV=VAL...] : run one test process, print label test status wall user sys
import os,sys,time,subprocess,tempfile,re
label,binp,prod,test=sys.argv[1:5]; binp=os.path.abspath(binp); prod=os.path.abspath(prod); cwd={'base':'/tmp/claude-0/s/312600814921/scratchpad/wt-base'}.get(label.split('-')[0],'/home/user/zeros3')
env=dict(os.environ); env.update(dict(a.split('=',1) for a in sys.argv[5:]))
env['ZEROS3_TEST_BIN']=prod
d=tempfile.mkdtemp(dir='/tmp/claude-0/s/312600814921/scratchpad/tmp'); env['TMPDIR']=d
t=time.time()
p=subprocess.Popen([binp,'-test.run','^'+test+'$','-test.count=1','-test.v','-test.timeout','30m'],cwd=cwd,env=env,stdout=subprocess.PIPE,stderr=subprocess.STDOUT)
out=p.stdout.read().decode(errors='replace')
_,st,ru=os.wait4(p.pid,0)
w=time.time()-t
m=re.search(r'--- (PASS|FAIL|SKIP): '+test+r' ',out)
print(f"{label}\t{test}\t{m.group(1) if m else 'NONE'}\t{w:.2f}\t{ru.ru_utime:.2f}\t{ru.ru_stime:.2f}",flush=True)
subprocess.run(['rm','-rf',d])
