from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
a='''func (s *Store) newAuthReachCtx(res *reachabilityResult) *authReachCtx {
\ta := &authReachCtx{s: s, res: res, files: map[[32]byte]bool{}, recs: map[[32]byte]*authRecord{}, visited: map[[32]byte]bool{}, faulty: map[[32]byte]bool{}, live: map[[32]byte]bool{}, depth: map[[32]byte]int{}}
\tif s.authMay() {'''
b='''// newAuthClosureCtx is the exact per-body graph walker without whole-store
// inventory. Full reachability still adds inventory and diagnostics below.
func (s *Store) newAuthClosureCtx(res *reachabilityResult) *authReachCtx {
    return &authReachCtx{s: s, res: res, files: map[[32]byte]bool{}, recs: map[[32]byte]*authRecord{}, visited: map[[32]byte]bool{}, faulty: map[[32]byte]bool{}, live: map[[32]byte]bool{}, depth: map[[32]byte]int{}}
}
func (s *Store) newAuthReachCtx(res *reachabilityResult) *authReachCtx {
    a:=s.newAuthClosureCtx(res)
\tif s.authMay() {'''
assert s.count(a)==1
start=s.index('func (s *Store) authAvailable(');end=s.index('\ntype authVLoc',start);old=s[start:end].rstrip()
assert old.count('s.newAuthReachCtx(&res)')==1
candidate=old.replace('s.newAuthReachCtx(&res)','s.newAuthClosureCtx(&res)')
assert candidate.count('if rec.Size != man.TotalLength')==1
# The first successful observation does not guarantee a later load remains
# present. A disappearance already fails closed in mark; avoid dereferencing
# an absent record before reaching that exact closure check.
candidate=candidate.replace('if rec.Size != man.TotalLength {','if rec == nil { return true, errAuthMissing }\n\tif rec.Size != man.TotalLength {',1)
s=s.replace(a,b).replace(old,candidate)
Path(sys.argv[2]).write_text(s)
Path(sys.argv[3]).write_text('package main\nimport "fmt"\n'+old.replace('authAvailable(', 'stockAuthAvailable2311(',1)+'\n')
