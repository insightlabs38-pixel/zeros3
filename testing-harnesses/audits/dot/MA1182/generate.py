from pathlib import Path
p=Path(__file__).resolve().parent;s=(p/'src/zeros3.go').read_text()
a=s.index('func (s *Store) movePack(id string, from, to tier) error')
b=s.index('\n}',a)+2
f=s[a:b]
def one(x,y):
 global f
 assert f.count(x)==1,x
 f=f.replace(x,y,1)
one('var src *packInfo','''findStart:=ma1182Now()
 var src *packInfo''')
one('if src == nil {','ma1182End("source_lookup",findStart)\n if src == nil {')
one('staged, err := s.copyPackToTier(src.path, to)','''copyStart:=ma1182Now()
  staged,err:=s.copyPackToTier(src.path,to)
  ma1182End("copy_stage",copyStart)''')
one('if info, _, err := verifyPackFile(staged); err != nil || info.id != id {','''verifyStart:=ma1182Now()
  info,_,err:=verifyPackFile(staged)
  ma1182End("staged_verify",verifyStart)
  if err!=nil||info.id!=id{''')
one('pub, entries, err := loadPackFile(dst)','''checkStart:=ma1182Now()
 pub,entries,err:=loadPackFile(dst)''')
one('if err != nil || pub.id != id || len(entries) != src.records {','''ma1182End("published_check",checkStart)
 if err != nil || pub.id != id || len(entries) != src.records {''')
one('if err := s.addPack(pub, entries); err != nil {','''addStart:=ma1182Now()
 err=s.addPack(pub,entries)
 ma1182End("locator_append",addStart)
 if err!=nil{''')
s=s[:a]+f+s[b:]
a=s.index('func tierMove(storeDir string, opt tierMoveOptions)')
b=s.index('\n}',a)+2
f=s[a:b]
one('items, err := s.planTierMove(opt)','''planStart:=ma1182Now()
 items,err:=s.planTierMove(opt)
 ma1182End("plan",planStart)''')
one('defer s.reloadPacks()','''defer func(){mark:=ma1182Now();s.reloadPacks();ma1182End("final_reload",mark)}()''')
s=s[:a]+f+s[b:]
(p/'src/zeros3.go').write_text(s)
