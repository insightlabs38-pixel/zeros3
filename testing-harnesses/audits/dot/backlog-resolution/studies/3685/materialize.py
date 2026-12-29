from pathlib import Path
import sys,difflib
src=Path(sys.argv[1]).read_text()
old='''func (s *Store) volNeeds(r, base *VolumeRoot) ([]bundleChunkDesc, error) {
\tout, err := s.volNeedsOfMode(r, base, map[[32]byte]bool{}, base == nil)'''
new='''func (s *Store) volNeeds(r, base *VolumeRoot) ([]bundleChunkDesc, error) {
\tif base != nil {
\t\tif out, ok := s.volDeltaRepeatedNeeds(r, base); ok {
\t\t\treturn planBundleChunks(out)
\t\t}
\t}
\tout, err := s.volNeedsOfMode(r, base, map[[32]byte]bool{}, base == nil)'''
assert src.count(old)==1
s=src.replace(old,new)+'\n'+Path('studies/3685/helpers.go.txt').read_text()
Path('studies/3685/native.patch').write_text(''.join(difflib.unified_diff(src.splitlines(keepends=True),s.splitlines(keepends=True),fromfile='a/zeros3.go',tofile='b/zeros3.go')))
