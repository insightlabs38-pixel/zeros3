from pathlib import Path
p=Path(__file__).resolve().parent
s=(p.parent/'ma1176/src/zeros3.go').read_text()
a=s.index('func (s *Store) planTierMove(')
b=s.index('\n}',a)+2
f=s[a:b]
f=f.replace(' mode:=ma1176Mode.Load()\n','')
f=f.replace('if mode!=0&&len(ids)>=64&&len(st.packs)>=128{','if opt.All && len(ids)>=256 && len(st.packs)>=1024 {')
f=f.replace('''  if mode==1{
   positions=make(map[string]int,len(ids))
   for i,id:=range ids{positions[id]=i}
  }''','''  positions=make(map[string]int,len(ids))
  for i,id:=range ids{positions[id]=i}''')
f=f.replace('''   var k int;var ok bool
   if positions!=nil{k,ok=positions[p.id]}else{k,ok=slices.BinarySearch(ids,p.id)}''','''   k,ok:=positions[p.id]''')
f=f.replace(''' find := func(t tier,id string)*packInfo{
  if found!=nil{
   i:=0;var ok bool
   if positions!=nil{i,ok=positions[id]}else{i,ok=slices.BinarySearch(ids,id)}
   if !ok{return nil}''',''' find := func(t tier,id string,i int)*packInfo{
  if found!=nil{''')
f=f.replace('for _, id := range ids {','for i, id := range ids {').replace('find(opt.From, id)','find(opt.From,id,i)').replace('find(opt.To, id)','find(opt.To,id,i)')
assert 'mode' not in f and 'ma1176' not in f and f.count('find(opt.')==2
s=s[:a]+f+s[b:]
(p/'src/zeros3.go').write_text(s)
