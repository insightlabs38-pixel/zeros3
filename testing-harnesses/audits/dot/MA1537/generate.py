from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
t=s[s.index('type remoteLink struct'):s.index('// aheadBytes is how far a reader prefetches:')]
t=t.replace('func (l *remoteLink) begin()','func (l *remoteLink) begin(now time.Time)').replace('time.Now(), 0','now, 0')
t=t.replace('func (l *remoteLink) end(n int64)','func (l *remoteLink) end(n int64, now time.Time)').replace('time.Since(l.busyFrom)','now.Sub(l.busyFrom)')
stock=t
a=t.index('type remoteLink struct {')
b=t.index('const remoteLinkAlpha')
t=t[a:b].replace('type remoteLink struct','type candidateLink struct').replace('busyBytes int64','busyBytes int64\n\tperiodic bool')+t[b:]
a=t.index('func (l *remoteLink) begin(')
b=t.index('func ewma(')
t=t[a:b].replace('*remoteLink','*candidateLink')
t=t.replace('l.busyFrom, l.busyBytes = now, 0','l.busyFrom, l.busyBytes, l.periodic = now, 0, false')
a=t.index('func (l *candidateLink) end(')
t=t[:a]+'''func (l *candidateLink) end(n int64, now time.Time) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.busyBytes += n
	l.inflight--
	busy := now.Sub(l.busyFrom).Seconds()
	xfer := busy
	if !l.periodic {
		xfer = max(busy-l.rtt, busy/4)
	}
	if l.inflight > 0 {
		if busy < max(.250, 4*l.rtt) || l.busyBytes < 1<<20 {
			return
		}
		l.bw = ewma(l.bw, float64(l.busyBytes)/xfer)
		l.busyFrom, l.busyBytes, l.periodic = now, 0, true
		return
	}
	// A short remainder can contain few completions even when the link
	// stayed busy. Keep the most recent complete sample in that case.
	if l.periodic && (busy < max(.250, 4*l.rtt) || l.busyBytes < 1<<20) {
		return
	}
	if l.busyBytes >= 64<<10 && xfer > 0 {
		l.bw = ewma(l.bw, float64(l.busyBytes)/xfer)
	}
}
'''
decl='''type candidateLink struct {
    mu sync.Mutex
    inflight int
    busyFrom time.Time
    busyBytes int64
    periodic bool
    rtt,bw float64
}
'''
p=Path(__file__).resolve().parent/'src'/'estimator.go'
p.write_text('package estimator\nimport("sync";"time")\n'+stock+decl+t)
