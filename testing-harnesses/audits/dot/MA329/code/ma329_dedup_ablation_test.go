package main

import (
	"fmt"
	"reflect"
	"testing"
)

// Late allocation, borrowing only validated all-unique input.
func lazyRelay329(rows []syncChunkDescriptor, capHint bool) []syncChunkDescriptor {
	if len(rows) == 0 {
		return nil
	}
	seen := make(map[string]struct{}, len(rows))
	var unique []syncChunkDescriptor
	for i, r := range rows {
		if _, ok := seen[r.SHA256]; ok {
			if unique == nil {
				hint := i
				if capHint {
					hint = min(len(rows)-1, max(8, i*2))
				}
				unique = append(make([]syncChunkDescriptor, 0, hint), rows[:i]...)
			}
			continue
		}
		seen[r.SHA256] = struct{}{}
		if unique != nil {
			unique = append(unique, r)
		}
	}
	if unique == nil {
		return rows[:len(rows):len(rows)]
	}
	return unique
}

func BenchmarkMA329DedupAblation(b *testing.B) {
	for _, n := range []int{256, 16384, 131072} {
		pool := make([]string, n)
		for i := range pool {
			pool[i] = fmt.Sprintf("%064x", i)
		}
		for _, mode := range []string{"unique", "late", "early", "repeat16", "one"} {
			rows := make([]syncChunkDescriptor, n)
			for i := range rows {
				j := i
				switch mode {
				case "late":
					if i == n-2 {
						j = 0
					}
				case "early":
					if i == 1 {
						j = 0
					}
				case "repeat16":
					j = i % (n / 16)
				case "one":
					j = 0
				}
				rows[i] = syncChunkDescriptor{SHA256: pool[j], Length: 1 + int64(j)%19}
			}
			want := uniqueRelayChunks329(rows)
			for _, hint := range []bool{false, true} {
				if got := lazyRelay329(rows, hint); !reflect.DeepEqual(got, want) {
					b.Fatal(n, mode, hint)
				}
			}
			for _, arm := range []string{"stock", "lazy", "hint", "stock-repeat"} {
				b.Run(fmt.Sprintf("rows=%d/%s/%s", n, mode, arm), func(b *testing.B) {
					b.ReportAllocs()
					for range b.N {
						if arm == "lazy" || arm == "hint" {
							ma329Sink = lazyRelay329(rows, arm == "hint")
						} else {
							ma329Sink = uniqueRelayChunks329(rows)
						}
					}
				})
			}
		}
	}
}
