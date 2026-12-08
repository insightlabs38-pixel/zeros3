from pathlib import Path
from sys import argv
s=Path(argv[1]).read_text()
s=s.replace('ENTRY=struct.Struct("<33sIIII")','ENTRY=struct.Struct("<33sIIII?")')
s=s.replace('if mode=="observed":\n  yield from split(sorted(rows,key=lambda x:(x[0][:1],rank.get(x[0],2**63),x[0])))','''if mode in ("observed","P","PD"):
  choose=b"P" if mode=="P" else b"PD" if mode=="PD" else bytes(range(256))
  keep=[r for r in rows if r[0][0] in choose]
  for r in rows:
   if r[0][0] not in choose:yield [r]
  yield from split(sorted(keep,key=lambda x:(x[0][:1],rank.get(x[0],2**63),x[0])))''')
s=s.replace('if mode=="native":\n   k,b,r=g[0];z+=b;i+=ENTRY.pack(k,at,len(b),0,len(r))','''if len(g)==1:
   k,b,r=g[0];z+=b;i+=ENTRY.pack(k,at,len(b),0,len(r),False)''')
s=s.replace('ENTRY.pack(k,at,len(z)-at,at2,len(r))','ENTRY.pack(k,at,len(z)-at,at2,len(r),True)')
s=s.replace('for k,off,n,dx,l in ENTRY.iter_unpack(ii):','for k,off,n,dx,l,group in ENTRY.iter_unpack(ii):')
s=s.replace('ix[k]=(off,n,dx,l)','ix[k]=(off,n,dx,l,group)')
s=s.replace('at,n,dx,want=ix[k]','at,n,dx,want,group=ix[k]')
s=s.replace('if mode=="native":\n      if b!=orig[k][0]','if not group:\n      if b!=orig[k][0]')
s=s.replace('if lim and len(r)<=lim:', 'if group and lim and len(r)<=lim:').replace('elif lim:counters[5]+=1','elif group and lim:counters[5]+=1')
s=s.replace('if mode=="observed" and phase=="pre-scope":continue','if phase=="pre-scope":continue')
s=s.replace('(0,65536,262144,524288)','(65536,262144)')
s=s.replace('("native","similar","observed","native")','("native","observed","P","PD","native")')
Path(argv[2]).write_text(s)
