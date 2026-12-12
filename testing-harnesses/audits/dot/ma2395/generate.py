from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text();start=s.index('func (s *Store) maintRotateQuiet(');end=s.index('// maintWakeAt',start);a=s[start:end]
def sub(old,new):
    global a
    assert a.count(old)==1,(old,a.count(old));a=a.replace(old,new)
sub('(g.markSeq != rep.MarkSeq || g.markEvents != rep.segMarkEvents) || !g.exact', '(g.markSeq != rep.MarkSeq || g.markEvents != rep.segMarkEvents || g.blocks != blockLog) || !g.exact')
sub('''		g = s.segPrice(seq, size, es, live, blockLog)
		g.markSeq''','''        old := g
        var mask string
        if ma2395Reuse && quiet {
            mask = ma2395LiveMask(es, live)
        }
        if ma2395Reuse && quiet && old.exact && old.sampleOK && old.seq == seq && old.size == size && old.blocks == blockLog && old.mask == mask {
            g = old
            ma2395Reused++
            if fi, err := os.Stat(segPath(s.root, seq, g.v2)); err == nil {
                g.mtime = fi.ModTime()
            }
        } else {
            g = s.segPrice(seq, size, es, live, blockLog)
        }
        g.blocks, g.mask = blockLog, mask
		g.markSeq''')
sub('''		(g.markSeq != rep.MarkSeq || g.markEvents != rep.segMarkEvents) {''','''		(g.markSeq != rep.MarkSeq || g.markEvents != rep.segMarkEvents || g.blocks != blockLog) {''')
sub('type segGain struct {','''var ma2395Reuse bool
var ma2395Reused, ma2395Priced int

// Bits refer to ordinals of the same unpacked active segment; equality has no
// hash collision case. The sampler mutates its entries, so compute this first.
func ma2395LiveMask(es []packEntry, live *liveSet) string {
    b := make([]byte, (len(es)+7)/8)
    for i,e := range es {
        if live.has(e.sha) { b[i>>3] |= 1 << (i&7) }
    }
    return string(b)
}

type segGain struct {
    blocks uint8
    mask string
    sampleOK bool''')
sub('''	g := segGain{seq: seq, size: size}
	if len(es)''','''    ma2395Priced++
	g := segGain{seq: seq, size: size}
	if len(es)''')
sub('''	var saving float64
	if idx >= 0''','''	var saving float64
    g.sampleOK = u.LiveLogicalBytes == 0
	if idx >= 0''')
sub('''			saving = f
''','''			saving = f
            g.sampleOK = true
''')
p.write_text(s[:start]+a+s[end:])
