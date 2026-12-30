"""Official F2FS dump readback of actual source inode payloads."""
import pathlib,sys,json,hashlib,subprocess,os,tempfile,shutil
tools=pathlib.Path(sys.argv[1]).absolute()/'root/usr/sbin';root=pathlib.Path(sys.argv[2]).absolute();sha=lambda b:hashlib.sha256(b).hexdigest();env=dict(os.environ,LC_ALL='C.UTF-8');rows=[]
for q in json.load(open('studies/4566/out/result.json'))['rows']:
 image=root/q['file'];assert sha(image.read_bytes())==q['fileSHA'];out=[]
 for name,ino in (('alias',4),('empty',5),('large',6),('nested/text-天气',10),('sparse',9)):
  with tempfile.TemporaryDirectory(dir=str(root)) as w:
   p=subprocess.run([str(tools/'dump.f2fs'),'-i',f'0x{ino:x}',str(image)],cwd=w,env=env,input=b'y\n',stdout=subprocess.PIPE,stderr=subprocess.STDOUT,check=True);files=[x for x in (pathlib.Path(w)/'lost_found').rglob('*') if x.is_file() and not x.is_symlink()];assert len(files)==1,(ino,files);raw=files[0].read_bytes();x=next(z for z in q['entries'] if z['path']==name);exact=len(raw)==x['bytes'] and sha(raw)==x['sha'];lines=[z.strip() for z in p.stdout.decode(errors='replace').splitlines() if any(k in z for k in ('i_mode','i_size','i_links','i_inline','i_blocks','block_addr','i_extra_isize','i_nid['))];out.append(dict(path=name,inode=ino,bytes=len(raw),sha=sha(raw),expectedSHA=x['sha'],exact=exact,metadata=lines))
 rows.append(dict(feature=q['feature'],file=q['file'],fileSHA=q['fileSHA'],entries=out))
print(json.dumps(dict(rows=rows,files=len(rows),entries=sum(len(r['entries']) for r in rows),logicalBytes=sum(x['bytes'] for r in rows for x in r['entries'])),separators=(',',':')))
