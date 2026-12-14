from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:])
s=a.read_text()
start='func (s *Store) newAuthReachCtx(res *reachabilityResult) *authReachCtx {'
end='// load returns a record once per scan;'
i=s.index(start);j=s.index(end,i)
old=s[i:j]
new=old.replace(start,'''var ma3204Point atomic.Bool
var ma3204InventoryRows atomic.Int64

func (s *Store) newAuthReachCtx(res *reachabilityResult) *authReachCtx {
    return s.authReachContext(res,true)
}

func (s *Store) authReachContext(res *reachabilityResult, inventory bool) *authReachCtx {''').replace('if s.authMay() {','if inventory&&s.authMay() {').replace('res.authListed = list','res.authListed = list\n            ma3204InventoryRows.Add(int64(len(list)))')
s=s[:i]+new+s[j:]
x=s.index('func (s *Store) authAvailable(')
y=s.index('type authVLoc struct',x)
a0=s[x:y]
assert a0.count('a := s.newAuthReachCtx(&res)')==1
s=s[:x]+a0.replace('a := s.newAuthReachCtx(&res)','a := s.authReachContext(&res,!ma3204Point.Load())')+s[y:]
b.write_text(s)
