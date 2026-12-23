"""Remap the owner's source-map line numbers using exact source diffs."""
from pathlib import Path
import subprocess,re,sys
base,new=map(Path,sys.argv[1:3])
b=base.read_text().splitlines()
s=new.read_text().splitlines()
d=subprocess.run(['diff','-U0',str(base),str(new)],capture_output=True,text=True)
hunks=[]
for l in d.stdout.splitlines():
 m=re.match(r'@@ -(\d+)(?:,(\d+))? \+(\d+)(?:,(\d+))? @@',l)
 if m:
  a,c=int(m[1]),int(m[3]);n=int(m[2] or '1');k=int(m[4] or '1')
  hunks.append((a,n,c,k))
def remap(old):
 delta=0
 for a,n,c,k in hunks:
  if n==0:
   if old>a:delta+=k
  elif old>=a+n:delta+=k-n
  elif old>=a:return c+min(old-a,max(0,k-1))
  else:break
 return old+delta
start=next(i for i,l in enumerate(s) if l=='// Source map')
end=next(i for i in range(start+1,len(s)) if s[i].startswith('// ==='))
rows=[]
for i in range(start,end):
 m=re.match(r'//\s+(\d+)\s{3,}(.*)',s[i])
 if m:
  old=int(m[1]);rows.append((remap(old),m[2]))
idx=[i for i in range(start,end) if re.match(r'//\s+\d+\s{3,}',s[i])]
assert len(rows)==len(idx)
if len(sys.argv)>3:
 tag=sys.argv[3]
 marker,title={'f49':('const (\n\tappendOffsetHeader','Object offset append: exact root extension (F49)'), 'f47':('func protGF()','Pack protection sets: per-pack Reed–Solomon columns, domains and repair (F47)')}[tag]
 needle=marker.split('\n')[-1]
 l=next(i+1 for i,v in enumerate(s) if needle in v)
 rows.append((l,title))
rows.sort()
# Inserting one row shifts every section after the heading by one.
added=len(rows)-len(idx)
s[idx[0]:idx[-1]+1]=[f'// {n+added if n>idx[-1]+1 else n:8d}    {title}' for n,title in rows]
new.write_text('\n'.join(s)+'\n')
