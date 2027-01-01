package main

import (
	"math"
	"strconv"
	"testing"
)

func TestPlanCacheMiBOverflow5125(t *testing.T) {
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	largest := int64(math.MaxInt64 >> 20)
	tests := []struct {
		raw  string
		want int64
	}{
		{"", rgPlanCacheBudget}, {"-1", rgPlanCacheBudget}, {"bad", rgPlanCacheBudget}, {"0", 0}, {"1", 1 << 20}, {"64", 64 << 20},
		{strconv.FormatInt(largest, 10), largest << 20},
		{strconv.FormatInt(largest+1, 10), rgPlanCacheBudget},
		{strconv.FormatInt((largest+1)*2, 10), rgPlanCacheBudget},
		{strconv.FormatInt(math.MaxInt64, 10), rgPlanCacheBudget}, {"9223372036854775808", rgPlanCacheBudget},
	}
	for _, q := range tests {
		t.Run(q.raw, func(t *testing.T) {
			t.Setenv("ZEROS3_PLAN_CACHE", q.raw)
			c := s.newPlanCache(OptimizePolicy{})
			if c == nil || c.budget != q.want {
				t.Fatalf("override %q expected %d got %v", q.raw, q.want, c)
			}
		})
	}
	t.Setenv("ZEROS3_PLAN_CACHE", "off")
	if c := s.newPlanCache(OptimizePolicy{}); c != nil {
		t.Fatal("explicit off changed")
	}
}
