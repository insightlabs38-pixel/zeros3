from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
a=s.index('func (s *Store) buildAuthSimilarityStage(');z=s.index('\n// addNamespaceRoots',a);q=s[a:z]
needle='return s.writeAuthSimilarityStage(report, roots, nil, nil, false)'
assert q.count(needle)==1
q=q.replace(needle,'''// Roots are sorted under the exclusive store lock. The same
    // durable manifest identity can be reached from several snapshots.
    roots.compactExactManifestRoots()
    '''+needle)
s=s[:a]+q+s[z:]
mark='func (r *authRoots) len() int {'
assert s.count(mark)==1
s=s.replace(mark,'''// compactExactManifestRoots is for a full similarity build, not the
// refresh-path counting or liveness policies. Call on UUID-sorted roots.
func (r *authRoots) compactExactManifestRoots(){
 r.refs=slices.CompactFunc(r.refs,func(a,b authRootRef) bool{
  return a.sha==b.sha && bytes.Equal(r.arena[a.off:a.off+uint32(a.n)],r.arena[b.off:b.off+uint32(b.n)])
 })
}

'''+mark)
p.write_text(s)
