from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
def sub(a,b):
 global s
 assert s.count(a)==1,(a,s.count(a))
 s=s.replace(a,b)
sub('live           *liveSet\n\tExpiredUploads','live           *liveSet\n    segMarkEvents uint64 // events sampled before the authoritative mark\n\tExpiredUploads')
sub('rep.MarkSeq = ep.jSeq\n\tfireTestHook(hookMaintMarked)','rep.MarkSeq = ep.jSeq\n    rep.segMarkEvents=ep.idle.events\n\tfireTestHook(hookMaintMarked)')
sub('func (s *Store) maintRotateQuiet(rep *MaintReport, live *liveSet, blockLog uint8) {','''var ma2383Refresh atomic.Bool
var ma2383Prices atomic.Uint64

func (s *Store) maintRotateQuiet(rep *MaintReport, live *liveSet, blockLog uint8) {''')
sub('g.seq != sq || g.size != sz || !g.exact','''g.seq != sq || g.size != sz ||
          ma2383Refresh.Load() && (g.markSeq!=rep.MarkSeq || g.markEvents!=rep.segMarkEvents) || !g.exact''')
sub('g.exact = quiet // every record', '''g.markSeq,g.markEvents=rep.MarkSeq,rep.segMarkEvents
		g.exact = quiet // every record''')
sub('} else if g.seq != seq || g.size != size {','''} else if g.seq != seq || g.size != size ||
      ma2383Refresh.Load() && (g.markSeq!=rep.MarkSeq || g.markEvents!=rep.segMarkEvents) {''')
sub('exact bool      // priced at a quiet look (a growing segment\'s newest records may postdate the mark)','''exact bool      // priced at a quiet look (a growing segment's newest records may postdate the mark)
    markSeq,markEvents uint64 // inputs observed by this price's live mark''')
sub('g := segGain{seq: seq, size: size}\n\tif len(es) == 0 {','ma2383Prices.Add(1)\n\tg := segGain{seq: seq, size: size}\n\tif len(es) == 0 {')
p.write_text(s)
