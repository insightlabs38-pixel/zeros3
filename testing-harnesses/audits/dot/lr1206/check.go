package main

import (
	"fmt"
	"math"
	"testing"
	"time"
)

func TestLR1206ExactAgeBounds(t *testing.T) {
	profiles, fixed, variable, checked := 0, 0, 0, 0
	const day = 24 * time.Hour
	for _, store := range []float64{math.SmallestNonzeroFloat64, .002, .02, 17} {
		for _, read := range []float64{0, .003, .1, 10} {
			for _, get := range []float64{0, .001, .01} {
				for _, put := range []float64{0, .004, .05} {
					for _, min := range []float64{0, 7, 30.25, 90, 3650} {
						for _, horizon := range []float64{0, 1, 7, 30, 364.25, 1000, 3650} {
							p := remoteCleaning{StorageGBMonth: store, ReadGB: read, GetPer1000: get, PutPer1000: put, MinStorageDays: min, HorizonDays: horizon}
							if e := p.validate(); e != nil {
								t.Fatal(e)
							}
							profiles++
							cap := horizon
							if cap == 0 {
								cap = 364
							}
							last := time.Duration(math.Ceil(math.Max(7, math.Max(cap, min)))) * day
							for _, size := range []int64{1, 24576, 7 << 20, 256 << 20, math.MaxInt64} {
								for _, live := range []int64{0, 1, size / 4, size - size/20, size} {
									lo, hi := p.clean(size, live, 0), p.clean(size, live, last)
									if lo && !hi {
										t.Fatal("age monotonicity ceiling failed")
									}
									if lo == hi {
										fixed++
									} else {
										variable++
									}
									ages := []time.Duration{-day, 0, day, 7*day - 1, 7 * day, 7*day + 1, time.Duration(min * float64(day)), last / 3, last, last + day}
									for _, a := range ages {
										v := p.clean(size, live, a)
										checked++
										if (lo == hi && v != lo) || (lo && !v) || (v && !hi) {
											t.Fatalf("age bound differs: %#v size=%d live=%d age=%v", p, size, live, a)
										}
										if min == 0 && horizon > 0 && horizon <= 7 && lo != v {
											t.Fatal("configuration-only early age skip differs")
										}
									}
								}
							}
						}
					}
				}
			}
		}
	}
	fmt.Printf("profiles=%d fixed=%d variable=%d decisions=%d\n", profiles, fixed, variable, checked)
}
