"""Materialize an audit-only source: add telemetry at exact owner scheduler sites."""
import pathlib,sys,difflib
p=pathlib.Path(__file__).parent;old=pathlib.Path(sys.argv[1]).read_text();s=old
def insert(anchor,add):
 global s
 assert s.count(anchor)==1,anchor
 s=s.replace(anchor,anchor+add,1)
insert('func (q *optSched) nextDue() (time.Time, bool) {','\n start3694:=time.Now();defer func(){sched3694.nextCalls.Add(1);sched3694.nextNS.Add(uint64(time.Since(start3694)))}()')
insert('func (q *optSched) nextDue() (time.Time, bool) {\n start3694:=time.Now();defer func(){sched3694.nextCalls.Add(1);sched3694.nextNS.Add(uint64(time.Since(start3694)))}()\n\tq.mu.Lock()','\n sched3694.rows.Add(uint64(len(q.fams)))')
insert('func (q *optSched) note(ck string, n int64) {','\n start3694:=time.Now();defer func(){sched3694.noteCalls.Add(1);sched3694.noteNS.Add(uint64(time.Since(start3694)))}()')
a=s.index('func (q *optSched) wake() {');b=s.index('\n}',a);f=s[a:b].replace('case q.poke <- struct{}{}:','case q.poke <- struct{}{}:\n sched3694.wakeSent.Add(1)').replace('default:','default:\n sched3694.wakeCoalesced.Add(1)');s=s[:a]+f+s[b:]
insert('func (q *optSched) take() (scopes []optScope, whole bool, oldest time.Time, ok bool) {','\n start3694:=time.Now();defer func(){sched3694.takeCalls.Add(1);sched3694.takeNS.Add(uint64(time.Since(start3694)));if ok{sched3694.takes.Add(1)}}()')
p.joinpath('instrument.patch').write_text(''.join(difflib.unified_diff(old.splitlines(True),s.splitlines(True),fromfile='a/zeros3.go',tofile='b/zeros3.go',n=3)))
