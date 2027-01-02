import subprocess,sys,re,time,os,hashlib,json
d=sys.argv[1]; os.makedirs(d,exist_ok=True); out={}
for part in re.split(r'^-- ',open(sys.argv[2]).read(),flags=re.M)[1:]:
    head,sql=part.split('\n',1); name=head.split(':')[0].strip(); sql=' '.join(sql.split())
    t=time.time(); p=subprocess.run([os.environ['PGB']+'/psql','-h',os.environ['PGH'],'-U','lab','postgres','-X','--csv','-P','null=\\N','-c',sql],capture_output=True)
    if p.returncode: print(name,'ERROR',p.stderr.decode()); continue
    open(f'{d}/{name}.csv','wb').write(p.stdout); n=p.stdout.count(b'\n')-1
    print(f'{name:18} {n:6} lines {1000*(time.time()-t):7.0f} ms {hashlib.sha256(p.stdout).hexdigest()[:12]}', p.stdout.split(b"\n")[1][:70].decode('utf8','replace'))
