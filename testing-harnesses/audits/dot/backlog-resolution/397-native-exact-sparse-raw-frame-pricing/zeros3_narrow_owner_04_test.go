package main

// Exact owner test helper declarations extracted from zeros3_b6_test.go.
import (
	"context"
)

func b6Policy(p OptimizePolicy) OptimizePolicy {
	if p.Order == "" {
		p.Order = "oldest"
	}
	p.AllowDelta = true
	if p.Profile == "" {
		p.Profile = "archive"
	}
	return p
}

func (l *authLab) optimize(p OptimizePolicy) OptimizeReport {
	l.t.Helper()
	rep, err := l.s.AuthorityOptimize(context.Background(), b6Policy(p))
	if err != nil {
		l.t.Fatal(err)
	}
	return rep
}
