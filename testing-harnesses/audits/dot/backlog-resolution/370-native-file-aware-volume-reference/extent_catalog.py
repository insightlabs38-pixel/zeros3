import sys,os,pathlib,re,subprocess,hashlib
root=pathlib.Path('.').resolve()
basedir=root/'tool/usr/lib/x86_64-linux-gnu'
tool=root/'tool/usr/sbin/debugfs'
env=dict(os.environ,LD_LIBRARY_PATH=str(basedir))
pat=re.compile(r"^\s*(\d+)\s*/\s*(\d+)\s+\d+\s*/\s*\d+\s+(\d+)\s*-\s*(\d+)\s+(\d+)\s*-\s*(\d+)\s+(\d+)(?:\s+(.*))?$")
for label in ['A','B']:
 tree=root/f'tree{label}'
 image=root/f'image{label}.ext4'
 files=sorted(str(p.relative_to(tree)) for p in tree.rglob('*') if p.is_file())
 assert all(not any(c.isspace() or c in '\\"' for c in f) for f in files)
 commands=root/f'commands{label}.txt'
 commands.write_text(''.join('dump_extents /'+f+'\n' for f in files))
 r=subprocess.run([str(tool),'-f',str(commands),str(image)],env=env,capture_output=True,text=True,check=True)
 (root/f'debugfs{label}.txt').write_text(r.stdout+r.stderr)
 ext={f:[] for f in files};current=None
 for line in r.stdout.splitlines():
  if line.startswith('debugfs: dump_extents /'):
   current=line.split('/',1)[1]
  elif m:=pat.match(line):
   depth,total,l0,l1,p0,p1,n=map(int,m.groups()[:7])
   if depth!=total: continue
   assert current in ext,(current,line)
   assert l1-l0+1==p1-p0+1==n,(current,line)
   flags=(m.group(8) or '').strip()
   if flags: raise ValueError((current,flags))
   size=(tree/current).stat().st_size
   length=min(n*4096,size-l0*4096)
   if length>0:ext[current].append((l0*4096,p0*4096,length))
 with image.open('rb') as img, (root/f'extents{label}.tsv').open('w') as o, (root/f'files{label}.tsv').open('w') as fileout:
  occupied=[]
  covered=0; gaps=0
  for f in files:
   b=(tree/f).read_bytes()
   fileout.write(f"{len(b)}\t{hashlib.sha256(b).hexdigest()}\t{f}\n")
   cursor=0
   for logical,physical,n in sorted(ext[f]):
    assert logical>=cursor and logical+n<=len(b)
    assert not any(b[cursor:logical]),(f,'nonzero hole')
    img.seek(physical);assert img.read(n)==b[logical:logical+n],(f,logical,physical,n)
    o.write(f"{f}\t{logical}\t{physical}\t{n}\n")
    occupied.append((physical,physical+n,f))
    covered+=n;gaps+=logical-cursor;cursor=logical+n
   assert not any(b[cursor:]),(f,'nonzero tail')
   gaps+=len(b)-cursor
  occupied.sort()
  for a,b in zip(occupied,occupied[1:]):assert a[1]<=b[0],(a,b)
  print(f"{label}: files={len(files)} extents={len(occupied)} file_bytes={covered+gaps} exact_mapped={covered} sparse_holes={gaps} image_bytes={image.stat().st_size}")
