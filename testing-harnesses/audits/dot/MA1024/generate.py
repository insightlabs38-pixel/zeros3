from pathlib import Path
p=Path(__file__).resolve().parent
s=(p.parent/'df6566/pristine/zeros3.go').read_text()
a=s.index('func deflateTranslateRead(');b=s.index('// 16e7. Deep canonical streams',a);r=s[a:b]
x=r.index('\tvar p *deflateTranslatePlan')
y=r.index('\t\tif !ok {',r.index('\t\tsize, ok := sizes[id]'))
r=r[:x]+'''
 mode:=ma1024Mode.Load()
 var p *deflateTranslatePlan
 var owned *ma1024Deflate
 if c.env.Cache!=nil{
  v:=c.env.Cache.getDerived(c.ID)
  if mode==1||mode==2{
   if old,ok:=v.(*ma1024Deflate);ok&&old.mode==mode{owned,p=old,old.plan}
  }else{p,_=v.(*deflateTranslatePlan)}
 }
 if p==nil{
  var err error
  p,err=parseDeflateTranslate(c.Rep.Recipe)
  if err!=nil{return err}
  if c.env.Cache!=nil&&mode!=1&&mode!=2{
   c.env.Cache.putDerived(c.ID,p,int64(1024*len(p.index.Frames)+512*len(p.index.SourceTables)+len(c.Rep.Recipe)))
  }
 }
 if int64(p.index.Size)!=c.Rep.Size{return errDeflateTranslate}
 if owned==nil{
  ma1024Built.Add(1)
  owned=&ma1024Deflate{plan:p,mode:mode}
  if mode==2{
   owned.rows=make([]ma1024Member,0,len(c.Rep.Members))
   for _,m:=range c.Rep.Members{
    if m.Role!=repStored||m.Size<1||m.Size>repDirectMax{return errDeflateTranslate}
    owned.rows=append(owned.rows,ma1024Member{m.SHA,m.Size})
   }
   slices.SortFunc(owned.rows,func(a,b ma1024Member)int{return bytes.Compare(a.id[:],b.id[:])})
   for i:=1;i<len(owned.rows);i++{a,b:=owned.rows[i-1],owned.rows[i];if a.id==b.id&&a.n!=b.n{return errDeflateTranslate}}
  }else{
   owned.sizes=make(map[[32]byte]int64,len(c.Rep.Members))
   for _,m:=range c.Rep.Members{
    if m.Role!=repStored||m.Size<1||m.Size>repDirectMax{return errDeflateTranslate}
    if n,have:=owned.sizes[m.SHA];have&&n!=m.Size{return errDeflateTranslate}
    owned.sizes[m.SHA]=m.Size
   }
  }
  if c.env.Cache!=nil&&(mode==1||mode==2){
   charge:=int64(1024*len(p.index.Frames)+512*len(p.index.SourceTables)+len(c.Rep.Recipe))
   if mode==2{charge+=int64(cap(owned.rows))*40+64}else{charge+=int64(len(owned.sizes))*56+64}
   c.env.Cache.putDerived(c.ID,owned,charge)
  }
 }
 out,_,err:=p.readContext(c.env.replayCtx,int(off),int(n),len(c.Rep.Recipe),func(id [32]byte)([]byte,error){
  size,ok:=owned.find(id)
'''+r[y:]
r=r.replace('return c.getExact(id, size)','ma1024Sourced.Add(size)\n return c.getExact(id,size)')
helpers='''
type ma1024Member struct{id [32]byte;n int64}
type ma1024Deflate struct{
 plan *deflateTranslatePlan
 mode int64
 sizes map[[32]byte]int64
 rows []ma1024Member
}
func (m *ma1024Deflate)find(id [32]byte)(int64,bool){
 if m.mode!=2{n,ok:=m.sizes[id];return n,ok}
 i:=sort.Search(len(m.rows),func(i int)bool{return bytes.Compare(m.rows[i].id[:],id[:])>=0})
 if i==len(m.rows)||m.rows[i].id!=id{return 0,false}
 return m.rows[i].n,true
}
'''
(p/'src'/'zeros3.go').write_text(s[:a]+helpers+r+s[b:])
