def transform(s):
 pairs=[
 ('little,hasFill bool}','little,hasFill bool;fixed int}'),
 ('p[0]!=2||p[1]!=0||p[2]==0','p[0]!=2||p[1]>p[4]*8||p[2]==0'),
 ('p[6]==0,p[7]==1},nil','p[6]==0,p[7]==1,int(p[1])},nil'),
 ('||p.hasFill&&nb==0{return fail("body extent")}','||p.hasFill&&nb==0||p.fixed>0&&nb!=p.fixed{return fail("body extent")}'),
 ('nb=min(nb,p.width)}\n n,e:=hdf5ScalePayloadBytes','nb=min(nb,p.width)};if p.fixed>0{nb=p.fixed}\n n,e:=hdf5ScalePayloadBytes')]
 for a,b in pairs:
  assert s.count(a)==1,(a,s.count(a));s=s.replace(a,b)
 return s
