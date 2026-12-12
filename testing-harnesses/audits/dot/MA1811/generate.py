from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
s=s.replace('type packEncoding struct {','type packEncoding struct {\n ma1811PrivateFDs bool',1)
a=s.index('func (s *Store) repack(rr')
b=s.index('func (s *Store) selectReblockable',a)
x=s[a:b]
o='enc.isolate = true'
assert x.count(o)==1
x=x.replace(o,o+'''
 if ma1811Mode && !opt.Compress && !opt.VerifiedRaw && opt.BlockLog==0 {
  enc.ma1811PrivateFDs=len(sel)>0
  for _,u:=range sel{if u.tier!=tierHot{enc.ma1811PrivateFDs=false;break}}
 }''')
s=s[:a]+x+s[b:]
a=s.index('func (s *Store) carryLivePacksOnce')
b=s.index('func (s *Store) repackStore',a) if 'func (s *Store) repackStore' in s[a:] else s.index('func repackStore(',a)
x=s[a:b]
o='read := func(sum [32]byte) ([]byte, error) { return s.casReadExcluding(sum, nil) }'
assert x.count(o)==1
x=x.replace(o,o+'''
 if enc.ma1811PrivateFDs {
  limit:=min(16,packFDLimit())
  if limit>0{
   local:=&packFDCache{max:limit,m:make(map[string]*packFD)}
   local.lru.next,local.lru.prev=&local.lru,&local.lru
   defer func(){ma1811Opens+=local.opens.Load();local.close()}()
   read=func(sum [32]byte)([]byte,error){
    h:=packHandles{fds:local}
    defer h.close()
    return s.casReadH(sum,nil,&h)
   }
  }
 }''')
s=s[:a]+x+s[b:]
s+='\nvar ma1811Mode bool\nvar ma1811Opens int64\n'
p.write_text(s)
