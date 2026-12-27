from pathlib import Path
import re,sys
src=Path(sys.argv[1]);s=src.read_text()
def one(a,b):
 global s
 assert s.count(a)==1,a[:120]
 s=s.replace(a,b,1)
# Scope cache-only, not arbitrary matcher constructors.
one('''type authIdxCache struct {
\tgets''','''type authIdxCache struct {
\tforceWide bool // reference/control: preserve full-width cached stepped table
\tgets''')
a='x, err := dwDcoreBuildIndex([][]byte{b}, p)'
assert s.count(a)==1
one(a,'x, err := dwDcoreBuildIndexNMode([][]byte{b}, p, nil, 1, !c.forceWide)')
one('e.cost = int64(len(x.table))*8 + int64(cap(b))','e.cost = int64(cap(x.table)+cap(x.bloom))*8 + int64(cap(x.narrowLow))*4 + int64(cap(x.narrowHigh))*3 + int64(cap(b))')
a='\ttable  []uint64 // tag<<posBits | (virtual offset + 1); 0 = empty'
one(a,a+'\n\tnarrowLow []uint32 // cached single stepped base: position24 and tag low8\n\tnarrowHigh [][3]byte // tag high8 and both original side checks')
a='func dwDcoreBuildIndexN(bases [][]byte, p dwDcoreParams, recycle *[]uint64, workers int) (*dwDcoreIndex, error) {'
one(a,a+'''
\treturn dwDcoreBuildIndexNMode(bases, p, recycle, workers, false)
}

func dwDcoreBuildIndexNMode(bases [][]byte, p dwDcoreParams, recycle *[]uint64, workers int, narrow bool) (*dwDcoreIndex, error) {''')
a='''\tif recycle != nil && len(*recycle) >= 1<<tbits {
\t\tx.table = (*recycle)[:1<<tbits]'''
one(a,'''\tif narrow && x.step > 0 && len(bases) == 1 && total < 1<<24 && recycle == nil {
\t\tx.narrowLow = make([]uint32, 1<<tbits)
\t\tx.narrowHigh = make([][3]byte, 1<<tbits)
\t} else if recycle != nil && len(*recycle) >= 1<<tbits {
\t\tx.table = (*recycle)[:1<<tbits]''')
a='func (x *dwDcoreIndex) insertStep(m uint64, voff int64, sides uint64) {'
one(a,a+'''
\tif x.narrowLow != nil {
\t\tx.insertStepNarrow(m, voff, sides)
\t\treturn
\t}''')
a='func (x *dwDcoreIndex) bestStep(t []byte, i, lo int, m uint64, hint int64, loc int, dc *dwDcore_diags) (n, back, bi int, off int64) {'
one(a,a+'''
\tif x.narrowLow != nil {
\t\treturn x.bestStepNarrow(t, i, lo, m, hint, loc, dc)
\t}''')
a='''\t\t\tfor _, h := range hs[:m] { // as insertMixed: the batch's cache misses overlap
\t\t\t\tx.bloom[h>>x.bshift] |= dwDcore_stepBits(h)
\t\t\t\ttouch += x.table[h>>x.tshift]
\t\t\t}'''
one(a,'''\t\t\tif x.narrowLow != nil {
\t\t\t\tfor _, h := range hs[:m] {
\t\t\t\t\tx.bloom[h>>x.bshift] |= dwDcore_stepBits(h)
\t\t\t\t\ttouch += uint64(x.narrowLow[h>>x.tshift])
\t\t\t\t}
\t\t\t} else {
\t\t\t\tfor _, h := range hs[:m] { // as insertMixed: the batch's cache misses overlap
\t\t\t\t\tx.bloom[h>>x.bshift] |= dwDcore_stepBits(h)
\t\t\t\t\ttouch += x.table[h>>x.tshift]
\t\t\t\t}
\t\t\t}''')
ref=Path(__file__).with_name('step-reference.go.part').read_text()
one('func (x *dwDcoreIndex) indexStep(bi int, b []byte, workers int) {',ref+'\n\nfunc (x *dwDcoreIndex) indexStep(bi int, b []byte, workers int) {')
Path(sys.argv[2]).write_text(s)
