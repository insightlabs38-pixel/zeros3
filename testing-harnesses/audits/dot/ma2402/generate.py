from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
def sub(a,b):
    global s
    assert s.count(a)==1,(a,s.count(a))
    s=s.replace(a,b)
a=s.index('func (g *rgGraph) windex(');b=s.index('// ---- DF84:',a);block=s[a:b]
old='''	e, err := p.acquire(k, dwDcoreWIndexBytes(un.size, ap), false, func() ([]byte, *dwDcoreWIndex, error) {
		x, err := dwDcoreBuildWIndex(base, un.size, ap, workers, &un.sha)'''
assert block.count(old)==1
block=block.replace(old,'''    stock, compact := dwDcoreWIndexBytes(un.size, ap, false), dwDcoreWIndexBytes(un.size, ap, true)
    if compact >= stock { compact=0 }
	e, err := p.acquireLayout(k, stock, compact, false, func(packed bool) ([]byte, *dwDcoreWIndex, error) {
	    if packed {ma2402PackedBuilds.Add(1)} else {ma2402PlainBuilds.Add(1)}
		x, err := dwDcoreBuildWIndexLayout(base, un.size, ap, workers, &un.sha, packed)''')
s=s[:a]+block+s[b:]
sub('''func (p *rgWinPool) acquire(k rgWinKey, cost int64, fit bool, build func() ([]byte, *dwDcoreWIndex, error)) (*rgWinEnt, error) {
	p.mu.Lock()''','''func (p *rgWinPool) acquire(k rgWinKey, cost int64, fit bool, build func() ([]byte, *dwDcoreWIndex, error)) (*rgWinEnt, error) {
    return p.acquireLayout(k,cost,0,fit,func(_ bool)([]byte,*dwDcoreWIndex,error){return build()})
}

// ma2402UsePacked must run under p.mu for a cache miss, before eviction.
func (p *rgWinPool) ma2402UsePacked(cost, compact int64) bool {
    if compact==0||ma2402Mode==0 { return false }
    if ma2402Mode==1 {return true}
    if p.used+cost<=p.budget {return false}
    if ma2402Mode==2 {return p.used+compact<=p.budget}
    var floor int64
    for _,e:=range p.m {
       if e.refs>0 {floor+=e.cost}
    }
    return floor+compact<=p.budget
}

func (p *rgWinPool) acquireLayout(k rgWinKey, cost, compact int64, fit bool, build func(bool) ([]byte, *dwDcoreWIndex, error)) (*rgWinEnt, error) {
	p.mu.Lock()''')
sub('''	p.evictLocked(cost)
	if fit && p.used+cost > p.budget''','''    packed:=p.ma2402UsePacked(cost,compact)
    if packed {cost=compact}
	p.evictLocked(cost)
	if fit && p.used+cost > p.budget''')
sub('''	src, idx, err := build()
	p.mu.Lock()''','''	src, idx, err := build(packed)
	p.mu.Lock()''')
sub('func dwDcoreWIndexBytes(size int64, p dwDcoreParams) int64 {','func dwDcoreWIndexBytes(size int64, p dwDcoreParams, packed bool) int64 {')
sub('return dwDcoreWSlotBytes(size)<<tbits + dwDcoreWSlotPad(size)','n:=dwDcoreWSlotBytes(size,packed)\n    return n<<tbits + 8 - n')
sub('var ma2394Packed bool // true before an experimental pass starts; never changed mid-pass','''var ma2402Mode int // set only in an isolated subprocess before the optimizer runs
var ma2402PackedBuilds,ma2402PlainBuilds atomic.Uint64''')
sub('func dwDcoreWSlotBytes(size int64) int64 {\n\tif !ma2394Packed {','func dwDcoreWSlotBytes(size int64, packed bool) int64 {\n\tif !packed {')
a=s.index('func dwDcoreWSlotPad(');b=s.index('// DefaultWParams',a);s=s[:a]+s[b:]
sub('''func dwDcoreBuildWIndex(base io.ReaderAt, size int64, p dwDcoreParams, workers int, known *[32]byte) (*dwDcoreWIndex, error) {
	if !p.valid()''','''func dwDcoreBuildWIndex(base io.ReaderAt, size int64, p dwDcoreParams, workers int, known *[32]byte) (*dwDcoreWIndex, error) {
    return dwDcoreBuildWIndexLayout(base,size,p,workers,known,false)
}

func dwDcoreBuildWIndexLayout(base io.ReaderAt, size int64, p dwDcoreParams, workers int, known *[32]byte, packed bool) (*dwDcoreWIndex, error) {
	if !p.valid()''')
sub('x.width = uint64(dwDcoreWSlotBytes(size))','x.width = uint64(dwDcoreWSlotBytes(size,packed))')
p.write_text(s)
