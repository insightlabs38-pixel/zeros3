from pathlib import Path
p=Path(__file__).resolve().parent
s=(p/'src/zeros3.go').read_text()
def one(a,b):
 global s
 assert s.count(a)==1,a
 s=s.replace(a,b,1)
one('func (s *Store) movePack(id string, from, to tier) error {','''func (s *Store) movePack(id string,from,to tier)error{
 return s.movePackWithCopy(id,from,to,nil)
}
func (s *Store) movePackWithCopy(id string, from, to tier, borrowed *[]byte) error {''')
one('s.copyPackToTier(src.path, to)','s.copyPackToTier(src.path,to,borrowed)')
one('func (s *Store) copyPackToTier(src string, t tier) (string, error) {','func (s *Store) copyPackToTier(src string,t tier,borrowed *[]byte)(string,error){')
a=s.index('func (s *Store) copyPackToTier(')
b=s.index('\n}',a)+2
f=s[a:b].replace('buf := make([]byte, 1<<20)','''var buf []byte
 if borrowed==nil{buf=make([]byte,1<<20)}else{
  if *borrowed==nil{*borrowed=make([]byte,1<<20)}
  buf=*borrowed
 }''')
assert f!=s[a:b];s=s[:a]+f+s[b:]
one('''defer s.reloadPacks()
	for _, it := range items {''','''defer s.reloadPacks()
 var copyBuffer []byte
 var borrowed *[]byte
 if ma1178Enabled.Load(){borrowed=&copyBuffer}
 for _,it:=range items{''')
one('s.movePack(it.ID, opt.From, opt.To)','s.movePackWithCopy(it.ID,opt.From,opt.To,borrowed)')
(p/'src/zeros3.go').write_text(s)
