from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
a=s.index('func (rs *locRunSet) ma2865BindFencedRuns(')
b=s.index('// build derives runs',a)
base=s[a:b]
compact=base.replace(') ma2865BindFencedRuns(',') ma2871CompactBind(',1)
for old,new in [
 ('\n\t\tkey locPackKey',''),
 ('\n\t\terr error','\n\t\tok bool'),
 ('\t\t\t\tprobes=append(probes,probe{fi:fi,key:key,expect:p})',
  '''				if len(probes)==2048&&cap(probes)<len(files){
					probes=slices.Grow(probes,len(files)-len(probes))
				}
				probes=append(probes,probe{fi:fi,expect:p})'''),
 ('p.value,p.size,p.err=ma2859Observe(p.key.t,p.key.id,files[p.fi].path,rs.ident)',
  '''var err error
				p.value,p.size,err=ma2859Observe(p.expect.info.tier,p.expect.info.id,files[p.fi].path,rs.ident)
				p.ok=err==nil'''),
 ('\twg.Wait()\n','\twg.Wait()\n\trs.ident=make(map[locPackKey]packIndexIdentity,len(probes))\n'),
 ('if p.err==nil{rs.ident[p.key]=p.value}',
  'if p.ok{rs.ident[locPackKey{p.expect.info.tier,p.expect.info.id}]=p.value}'),
 ('a.ok=a.ok&&p.err==nil&&','a.ok=a.ok&&p.ok&&')
]:
 assert compact.count(old)==1,(old,compact.count(old))
 compact=compact.replace(old,new,1)
base=base.replace('error){\n\ttype probe','error){\n\tif ma2871Variant.Load()==2{return rs.ma2871CompactBind(files,runs,lookup)}\n\ttype probe',1)
assert 'ma2871CompactBind(files,runs,lookup)' in base
base=base.replace('\twg.Wait()\n','\twg.Wait()\n\tif ma2871Variant.Load()==1{rs.ident=make(map[locPackKey]packIndexIdentity,len(probes))}\n',1)
Path(sys.argv[2]).write_text(s[:a]+'var ma2871Variant atomic.Int32\n\n'+base+compact+s[b:])
