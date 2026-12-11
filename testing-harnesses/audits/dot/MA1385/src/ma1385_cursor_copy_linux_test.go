package main

import (
	"fmt"
	"reflect"
	"runtime"
	"strings"
	"testing"
	"time"
)

var ma1385Page listObjectsV2Page

func TestMA1385CursorCopy(t *testing.T) {
	g1CDCSpecific(t, "layout")
	for _, lane := range []struct {
		name, delimiter string
		k               int
		stride          int
	}{
		{"short-flat", "", 12, 1}, {"long-flat", "", 790, 1}, {"long-groups", "/", 670, 3}, {"dense-groups", "/", 450, 13},
	} {
		t.Run(lane.name, func(t *testing.T) {
			root := t.TempDir()
			st, e := OpenStore(root)
			mustOK(t, e)
			mustOK(t, st.CreateBucket("b"))
			base := strings.Repeat("p", lane.k)
			for i := range 2600 {
				var key string
				if lane.delimiter == "" {
					key = fmt.Sprintf("%s%06d", base, i)
				} else {
					key = fmt.Sprintf("%s%06d/sub-%06d", base, i/lane.stride, i%lane.stride)
				}
				_, e = st.PutObject("b", key, []byte("exact fixture repeated payload"), "text/plain", nil)
				mustOK(t, e)
			}
			st.sealSegments()
			mustOK(t, st.Close())
			st, e = OpenStore(root)
			mustOK(t, e)
			defer st.Close()
			for _, limit := range []int{1, 31, 1000} {
				prev := ""
				for page := range 4 {
					old, e := st.listMA1385Baseline("b", "", lane.delimiter, prev, limit)
					mustOK(t, e)
					got, e := st.ListObjectsV2("b", "", lane.delimiter, prev, limit)
					mustOK(t, e)
					if !reflect.DeepEqual(old, got) {
						t.Fatal("results differ", lane.name, limit, page)
					}
					if !old.truncated {
						break
					}
					if old.lastConsumedKey == prev {
						t.Fatal("cursor did not move")
					}
					prev = old.lastConsumedKey
				}
			}
			a0, e := st.listMA1385Baseline("b", "", lane.delimiter, "", 1000)
			mustOK(t, e)
			t.Logf("MA1385 page lane=%s objects=%d groups=%d", lane.name, len(a0.contents), len(a0.commonPrefixes))
			invoke := []func(string, string, string, string, int) (listObjectsV2Page, error){st.listMA1385Baseline, st.ListObjectsV2}
			const repeats = 128
			for pair := range 7 {
				for slot := range 2 {
					mode := (pair + slot) % 2
					var a, b runtime.MemStats
					runtime.ReadMemStats(&a)
					t0 := time.Now()
					for range repeats {
						ma1385Page, e = invoke[mode]("b", "", lane.delimiter, "", 1000)
						if e != nil {
							t.Fatal(e)
						}
					}
					dt := time.Since(t0)
					runtime.ReadMemStats(&b)
					t.Logf("MA1385 lane=%s mode=%d pair=%d ns=%d alloc=%d", lane.name, mode, pair, dt.Nanoseconds()/repeats, (b.TotalAlloc-a.TotalAlloc)/repeats)
				}
			}
		})
	}
}

func TestMA1385BoundIdentity(t *testing.T) {
	for _, prefix := range []string{"", "/", "bucket/", "a\xff\xff", "\xff\xff", "文/"} {
		want := nsPrefixEnd(prefix)
		if want != "" {
			want = nsKey("b", want)
		}
		if got := listKeyAfterPrefix("b", prefix); got != want {
			t.Fatal("next bound differs", prefix, got, want)
		}
	}
}
