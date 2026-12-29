import pathlib,sys,subprocess,json,hashlib
base=pathlib.Path(sys.argv[1]);d=base/'zs-composefs3503';tool=d/'build/tools';rows=d.joinpath('original.dump').read_text().splitlines();out=[]
for line in rows:
 a=line.split(' ')
 if a[0]=='/large.bin':a[3]='2'
 if a[0]=='/nested/hard.bin':a[2]='@'+a[2];a[3]='2';a[8]='/large.bin'
 out.append(' '.join(a))
d.joinpath('declared-links.dump').write_text('\n'.join(out)+'\n');out.append('/obsolete 0 20000 1 1000 1000 0 1610000000.0 - - -');d.joinpath('declared-whiteout.dump').write_text('\n'.join(out)+'\n')
records=[]
for tag,v in [('links',0),('whiteout',1)]:
 results=[]
 for suffix in ['a','b']:
  p=d/f'declared-{tag}-{suffix}.cfs';digest=subprocess.check_output([str(tool/'mkcomposefs'),'--from-file',f'--min-version={v}',f'--max-version={v}','--threads=1','--print-digest',str(d/f'declared-{tag}.dump'),str(p)],text=True).strip()
  results.append((p.stat().st_size,hashlib.sha256(p.read_bytes()).hexdigest(),digest))
 assert results[0]==results[1]
 p=d/f'declared-{tag}-a.cfs';dump=subprocess.check_output([str(tool/'composefs-info'),'dump',str(p)],text=True);d.joinpath(f'declared-{tag}-result.dump').write_text(dump)
 a=[r for r in dump.splitlines()if r.startswith('/large.bin ')][0].split(' ');b=[r for r in dump.splitlines()if r.startswith('/nested/hard.bin ')][0].split(' ');assert a[3]==b[3]=='2' and b[2].startswith('@') and b[8]=='/large.bin'
 assert ('/obsolete 0 20000 ' in dump)==(v==1)
 assert not subprocess.check_output([str(tool/'composefs-info'),'--basedir='+str(d/'objects'),'missing-objects',str(p)])
 size,sha,digest=results[0];records.append(dict(profile=tag,version=v,size=size,sha256=sha,fsverity_digest=digest,hardlink=True,whiteout=v==1))
print(json.dumps(records,indent=2))
