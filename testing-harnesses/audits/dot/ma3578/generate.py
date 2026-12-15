from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:]);s=a.read_text()
def rep(old,new):
    global s
    assert s.count(old)==1,old
    s=s.replace(old,new,1)
rep('scratch  bool\n\tbuf, out []byte','scratch, rawScratch bool\n\tbuf, out []byte')
rep('if h != nil && h.scratch {\n\t\th.buf = slices.Grow', 'if h != nil && (h.scratch || (h.rawScratch && loc.codec == packCodecRaw)) {\n\t\th.buf = slices.Grow')
rep('func (s *Store) readAssemblePiece(p *assemblePiece, h *packHandles) {', '''var ma3578EnableRawScratch atomic.Bool

func (s *Store) readAssemblePiece(p *assemblePiece, h *packHandles, arena *[]byte) {''')
i=s.index('func (s *Store) readAssemblePiece(')
j=s.index('// mpPrefix',i)
v=s[i:j]
p='\tp.data, p.err = s.casReadH(p.sum, nil, h)'
assert v.count(p)==1
v=v.replace(p,'''	if arena != nil {
		h.rawScratch, h.buf = true, *arena
		defer func() {
			*arena = nil
			if cap(h.buf) <= 2*cdcMaxChunkSize { *arena = h.buf[:0] }
			h.rawScratch, h.buf = false, nil
		}()
	}
	p.data, p.err = s.casReadH(p.sum, nil, h)''')
s=s[:i]+v+s[j:]
rep('var ring [assembleLookahead]assemblePiece\n\tvar jobs', '''var ring [assembleLookahead]assemblePiece
	reuseRaw := ma3578EnableRawScratch.Load() && total >= 8<<20
	var inlineArena []byte
	var inlineScratch *[]byte
	if reuseRaw { inlineScratch = &inlineArena }
	var jobs''')
rep('jobs = make(chan *assemblePiece, assembleLookahead)\n\t\t\tfor range assembleWorkers', '''type job struct {p *assemblePiece; arena *[]byte}
			_ = (*job)(nil)
			jobs = make(chan assembleJob, assembleLookahead)
			for range assembleWorkers''')
# Only the assembler uses these fields, not other read-ahead queues.
i=s.index('func (s *Store) assembleMultipart(')
j=s.index('// buildManifestV1FromRefs',i)
v=s[i:j].replace('var jobs chan *assemblePiece','''type assembleJob struct {p *assemblePiece; arena *[]byte}
	var jobs chan assembleJob
	var arenaRing *[assembleLookahead][]byte''',1)
v=v.replace('type job struct {p *assemblePiece; arena *[]byte}\n\t\t\t_ = (*job)(nil)\n\t\t\tjobs = make(chan assembleJob, assembleLookahead)','''jobs = make(chan assembleJob, assembleLookahead)
			if reuseRaw { arenaRing = new([assembleLookahead][]byte) }''')
v=v.replace('for p := range jobs {\n\t\t\t\t\t\ts.readAssemblePiece(p, h)\n\t\t\t\t\t\tp.done <- struct{}{}','for item := range jobs {\n\t\t\t\t\t\ts.readAssemblePiece(item.p, h, item.arena)\n\t\t\t\t\t\titem.p.done <- struct{}{}')
v=v.replace('jobs <- p','''var arena *[]byte
				if arenaRing != nil { arena = &arenaRing[(issued-1)%assembleLookahead] }
				jobs <- assembleJob{p,arena}''')
v=v.replace('s.readAssemblePiece(p, inline)','s.readAssemblePiece(p, inline, inlineScratch)')
assert 'jobs <- assembleJob' in v and 's.readAssemblePiece(item.p, h, item.arena)' in v and 'jobs <- p' not in v
s=s[:i]+v+s[j:]
b.write_text(s)
