import pathlib,subprocess,sys,os,time,resource,json,hashlib
# one subprocess for one measurement so RUSAGE_CHILDREN maxrss is per command
out=pathlib.Path(sys.argv[1]);artifact=pathlib.Path(sys.argv[2]) if sys.argv[2]!='-' else None;cache=pathlib.Path(os.environ['GOCACHE'])
cmd=sys.argv[3:];start=time.monotonic();before=resource.getrusage(resource.RUSAGE_CHILDREN)
with out.with_suffix('.txt').open('wb') as f:r=subprocess.run(cmd,stdout=f,stderr=subprocess.STDOUT)
after=resource.getrusage(resource.RUSAGE_CHILDREN);wall=time.monotonic()-start
n=sum(p.stat().st_size for p in cache.rglob('*') if p.is_file())
rec={'command':cmd,'exit':r.returncode,'wall_seconds':wall,'user_seconds':after.ru_utime-before.ru_utime,'system_seconds':after.ru_stime-before.ru_stime,'max_child_rss_kib':after.ru_maxrss,'cache_logical_bytes':n}
if artifact is not None and artifact.is_file():
 rec['artifact_bytes']=artifact.stat().st_size;rec['artifact_sha256']=hashlib.sha256(artifact.read_bytes()).hexdigest()
out.with_suffix('.json').write_text(json.dumps(rec,indent=2)+'\n')
print(rec,flush=True);sys.exit(r.returncode)
