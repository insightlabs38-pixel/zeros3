from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
def repl(a,b):
 global s
 assert s.count(a)==1,a
 s=s.replace(a,b)
repl('znAdded   map[[32]byte]int64    // plan-only added bytes of ZN7 containers','''znAdded   map[[32]byte]int64    // plan-only added bytes of ZN7 containers
 znPriceKeys map[[32]byte][32]byte // ordered actual source/aux identity of that scalar''')
repl('znAdded: map[[32]byte]int64{}}','znAdded: map[[32]byte]int64{},znPriceKeys:map[[32]byte][32]byte{}}')
a=s.index('func (m *authMigrator) tryZN7(');b=s.index('\n}',a)+2;f=s[a:b]
needle='''var added int64
	if c := pol.cache; c != nil && !pol.CompactNumericBases && c.znAdded[o.sha] != 0 {'''
new='''var added int64
 var priceKey [32]byte
 if pol.cache!=nil && !pol.CompactNumericBases {
  // Same target is insufficient: source eligibility/order and imatrix
  // availability changed by the previous plan's admission decisions.
  var key rgPW
  key.i(int64(opts.Workers))
  key.i(o.man.TotalLength)
  key.i(int64(len(bases)))
  for _,b:=range bases {
   key.b=append(key.b,b.ID[:]...)
   key.i(b.Len)
  }
  key.i(int64(len(aux)))
  for _,a:=range aux {
   key.b=append(key.b,a.ID[:]...)
   key.i(int64(len(a.Data)))
  }
  priceKey=sha256.Sum256(key.b)
 }
 if c := pol.cache; c != nil && !c.stale && !pol.CompactNumericBases && c.znAdded[o.sha] != 0 && c.znPriceKeys[o.sha]==priceKey {'''
assert f.count(needle)==1;f=f.replace(needle,new)
needle='c.znAdded[o.sha] = added'
new='''c.znAdded[o.sha] = added
            if c.znPriceKeys==nil {c.znPriceKeys=make(map[[32]byte][32]byte)}
            c.znPriceKeys[o.sha]=priceKey'''
assert f.count(needle)==1
s=s[:a]+f.replace(needle,new)+s[b:]
Path(sys.argv[2]).write_text(s)
