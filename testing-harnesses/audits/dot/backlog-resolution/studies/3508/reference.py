from pathlib import Path
import sys,json,hashlib
p=Path(__file__).parent.parent/'3506/reference.py';s=p.read_text();exec(s[:s.index('base=pathlib.Path(sys.argv[1])')])
d=Path(sys.argv[1])/'zs-composefs3503';rows=[]
for tag,v in [('links',0),('whiteout',1)]:
 x=EROFS(d/f'declared-{tag}-a.cfs');h=x.rd(0,32);assert u32(h,12)==v;r=x.inode(x.root);attrs=x.xattrs(r);entries={n:i for n,i,_ in x.listdir(r)};a=entries['large.bin'];b=dict((a,b) for a,b,_ in x.listdir(x.inode(entries['nested'])))['hard.bin'];assert a==b and x.inode(a)['links']==2
 whiteout=None
 if v:
  n=x.inode(entries['obsolete']);a0=x.xattrs(n);assert n['mode']==0x8000 and n['size']==0 and a0=={'trusted.overlay.overlay.whiteout':b'','user.overlay.whiteout':b''};assert attrs['trusted.overlay.overlay.whiteouts']==attrs['user.overlay.whiteouts']==b'' and attrs['trusted.overlay.overlay.opaque']==attrs['user.overlay.opaque']==b'x';whiteout=dict(nid=n['nid'],raw_mode=n['mode'],size=n['size'],xattrs=sorted(a0))
 assert sum(x.inode(i)['mode']&0xf000==0x2000 for i in entries.values())==256
 rows.append(dict(profile=tag,version=v,shared_inode=a,links=2,synthetic_root_whiteouts=256,user_whiteout=whiteout))
print(json.dumps(rows,indent=2))
