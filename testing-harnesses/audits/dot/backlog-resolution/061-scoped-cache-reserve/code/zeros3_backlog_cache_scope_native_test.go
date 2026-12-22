package main

import (
	"fmt"
	"strconv"
	"testing"
	"time"
)

func TestBacklogCacheScopeNative61(t *testing.T) {
	l := df28Lab(t, 12)
	before := df28Warm(t, l)
	budget := max(int64(1), (before.Bytes+(1<<20)-1)/(1<<20))
	t.Setenv("ZEROS3_PLAN_CACHE", strconv.FormatInt(budget, 10))
	v := b5Text(6100, 512<<10)
	for i := range 10 {
		l.put(fmt.Sprintf("wide/v%02d", i), v)
		v = b5Mutate(v, uint64(6100+i), 32)
	}
	l.reclaim()
	at := time.Now()
	wide := df28Pass(t, l, OptimizePolicy{AuthPolicy: AuthPolicy{Bucket: "b", Prefix: "wide/"}})
	tw := time.Since(at)
	at = time.Now()
	prior := df28Pass(t, l, OptimizePolicy{AuthPolicy: AuthPolicy{Bucket: "b", Prefix: "f003/"}})
	tp := time.Since(at)
	l.exact("ordinary family cache scope comparison")
	t.Logf("warm bytes=%d budget MiB=%d wide skipped=%d evicted=%d written=%d bytes=%d elapsed=%s prior misses=%d written=%d elapsed=%s", before.Bytes, budget, wide.Skipped, wide.Evicted, wide.Written, wide.Bytes, tw, df28Misses(prior), prior.Written, tp)
}
