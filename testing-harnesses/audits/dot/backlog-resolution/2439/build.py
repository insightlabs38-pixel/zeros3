from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text();a=s.index('func (s *Store) expRemove(');b=s.index('// expParentKey',a);orig=s[a:b]
f=orig
needle='''		if _, _, err := s.capturedRoots(); err != nil {
			return err
		}
		s.vols.mu.Lock()
		at := s.vols.published'''
assert f.count(needle)==1
f=f.replace(needle,'''		at,err:=s.expHeldEpoch()
		if err!=nil{return err}
		fireTestHook("exp-remove-after-holder-scan")
		s.vols.mu.Lock()
		if s.vols.published!=at {s.vols.mu.Unlock();continue}''',1)
# avoid := redeclaration of existing err where native fenced remove is invoked.
f=f.replace('err := s.removeRootsIf(k, id, gens, all, func() error {','err = s.removeRootsIf(k, id, gens, all, func() error {',1)
helper='''// expHeldEpoch certifies one complete holder inventory at an unchanged native
// publication epoch. Removals delete cached holder records under vols.mu;
// a native tree publication advances published, so it must refresh first.
func (s *Store) expHeldEpoch()(uint64,error){
 for {
  s.vols.mu.Lock()
  if s.vols.expScanned && s.vols.expScanAt==s.vols.published {
   at:=s.vols.published;s.vols.mu.Unlock();return at,nil
  }
  s.vols.mu.Unlock()
  _,at,err:=s.capturedRoots()
  if err!=nil{return 0,err}
  s.vols.mu.Lock()
  if s.vols.published==at {
   s.vols.expScanned=true;s.vols.expScanAt=at;s.vols.mu.Unlock();return at,nil
  }
  s.vols.mu.Unlock()
 }
}

'''
s=s[:a]+helper+f+s[b:]
needle='expHeld   map[string][]string // by a capsule\'s generation: the generations it keeps from deletion (section 16zj6)'
assert s.count(needle)==1
s=s.replace(needle,needle+'''
	expScanned bool // a complete holder inventory was observed at expScanAt
	expScanAt uint64
''',1)
needle='if _, err := os.Lstat(s.rootPath(fileTreeKind, id, g)); err == nil { // removals wait for the lock'
assert s.count(needle)==1
s=s.replace(needle,'if _, err := os.Lstat(s.rootPath(fileTreeKind, id, g)); err == nil && s.vols.published==at { // removals wait for the lock; no stale publication cache',1)
Path(sys.argv[2]).write_text(s)
Path(sys.argv[3]).write_text('package main\nimport("errors";"fmt";"slices")\n'+orig.replace('expRemove(', 'stockExpRemove2439(',1))
