from pathlib import Path
import sys
p,q,t=map(Path,sys.argv[1:])
s=p.read_text()
a=s.index('func (f *nativeStreamFlights) await(')
b=s.index('func encodeNativeStreamPlan(',a)
exact=s[a:b]
out='''func (f *nativeStreamFlights) await(ctx context.Context, sums [][32]byte) error {
	f.mu.Lock()
	if len(f.active) == 0 {
		f.mu.Unlock()
		return nil
	}
	return f.awaitActiveLocked(ctx, sums)
}

type nativeStreamFlightSnapshot struct {
	done chan struct{}
	records []nativeStreamRecord
}

// awaitActiveLocked snapshots the immutable record rosters at the original
// lock boundary, then releases the lock before intersecting digest sets.
func (f *nativeStreamFlights) awaitActiveLocked(ctx context.Context, sums [][32]byte) error {
	var snapshot [maxNativeStreamFlights]nativeStreamFlightSnapshot
	n := 0
	for done, records := range f.active {
		snapshot[n] = nativeStreamFlightSnapshot{done, records}
		n++
	}
	f.mu.Unlock()
	var want map[[32]byte]bool
	if len(sums) > 4 {
		want = make(map[[32]byte]bool, len(sums))
		for _, sum := range sums {
			want[sum] = true
		}
	}
	var waits [maxNativeStreamFlights]chan struct{}
	waitN := 0
	for _, flight := range snapshot[:n] {
		if slices.ContainsFunc(flight.records, func(record nativeStreamRecord) bool {
			if want == nil {
				return slices.Contains(sums, record.sum)
			}
			return want[record.sum]
		}) {
			waits[waitN] = flight.done
			waitN++
		}
	}
	if waitN == 0 {
		return nil
	}
	ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	for _, done := range waits[:waitN] {
		select {
		case <-done:
		case <-ctx.Done():
			return errors.New("an authenticated stream may still be publishing these records")
		}
	}
	return nil
}

'''
s=s[:a]+out+s[b:]
a=s.index('func (f *nativeStreamFlights) start(')
assert s.count('if len(f.active) >= 32 {')==1
s=s[:a]+'''const maxNativeStreamFlights = 32

// start retains records as immutable until any observer of this flight returns.
'''+s[a:]
s=s.replace('if len(f.active) >= 32 {','if len(f.active) >= maxNativeStreamFlights {',1)
q.write_text(s)
t.write_text('package main\nimport("context";"errors";"slices";"time")\n'+exact.replace('func (f *nativeStreamFlights) await(','func ma2525Stock(f *nativeStreamFlights, ',1))
