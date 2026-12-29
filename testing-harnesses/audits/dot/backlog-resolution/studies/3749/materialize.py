import pathlib,sys,difflib
p=pathlib.Path(__file__).parent;old=pathlib.Path(sys.argv[1]).read_text();s=old
def swap(a,b):
 global s
 assert s.count(a)==1,(a[:100],s.count(a));s=s.replace(a,b,1)
swap('if at, ok := q.nextDue(); ok {','if at, ok := q.runnerDue(); ok {')
swap('notBefore time.Time // duty gap or failure backoff','notBefore time.Time // duty gap or failure backoff\n\tarmedAt time.Time // last loop deadline in scheduler-clock domain\n\tarmed bool')
swap('''	if f == nil {
		if len(q.fams) >= q.limit {
			q.collapse()
		}
		f = &optFamily{first: now}
		q.fams[sc] = f
		defer q.wake()
	}
	f.last, f.bytes = now, f.bytes+n''','''	if f == nil {
		collapsed := len(q.fams) >= q.limit
		if collapsed {
			q.collapse()
		}
		f = &optFamily{first: now, last: now}
		q.fams[sc] = f
		// An earlier timer is sufficient; the runner still scans on every
		// loop. Collapse can make debt due sooner and always wakes.
		if collapsed || !q.armed || f.dueAt(q.settle, q.maxDelay).Before(q.armedAt) {
			defer q.wake()
		}
	}
	f.last, f.bytes = now, f.bytes+n''')
swap('''func (q *optSched) nextDue() (time.Time, bool) {
	q.mu.Lock()''','''func (q *optSched) nextDue() (time.Time, bool) { return q.nextDueFor(false) }

// Only the maintenance loop records the deadline it will arm. Other queries
// must never suppress a notification on a runner that has no timer.
func (q *optSched) runnerDue() (time.Time, bool) { return q.nextDueFor(true) }

func (q *optSched) nextDueFor(arm bool) (time.Time, bool) {
	q.mu.Lock()''')
swap('''	// The runner's timer is real time; a test clock is translated to it.
	return time.Now().Add(at.Sub(q.now())), found''','''	if arm {
		q.armedAt, q.armed = at, found
	}
	// The runner's timer is real time; a test clock is translated to it.
	return time.Now().Add(at.Sub(q.now())), found''')
p.joinpath('native.patch').write_text(''.join(difflib.unified_diff(old.splitlines(True),s.splitlines(True),fromfile='a/zeros3.go',tofile='b/zeros3.go',n=3)))
