package main

// Exact owner test helper declarations extracted from zeros3_df147_group_test.go.
import (
	"net/http"
	"strconv"
)

func df147Fold(l *df146Lab) {
	l.t.Helper()
	s := l.srv.store
	df144Small(l.t, 1<<20)
	end := s.journal.end.Load()
	for i := range 4 {
		for j := range 60 {
			l.must(http.MethodPut, "filler", []byte("line of filler\n"), map[string]string{appendOffsetHeader: strconv.Itoa((i*60 + j) * 15)})
		}
		rep, err := s.maintainJournalSeal(1)
		if err != nil || rep.Fold != nil && rep.Fold.Error != "" {
			l.t.Fatalf("seal: %+v %v", rep, err)
		}
	}
	if m := s.journal.log.st.Load().lastRun(); m == nil || m.End < end {
		l.t.Fatalf("the runs end before %d: %+v", end, m)
	}
	l.must(http.MethodDelete, "filler", nil, nil)
}
