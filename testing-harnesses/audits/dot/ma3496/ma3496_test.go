package main

import (
	"bytes"
	"fmt"
	"net/http/httptest"
	"os"
	"testing"
	"time"
)

func TestMA3496CleanCountPriceSigned(t *testing.T) {
	useProductionLayout(t)
	for _, raw := range []bool{false, true} {
		t.Run(fmt.Sprint(raw), func(t *testing.T) {
			old, base, target := df16History(3496, 180<<10)
			l := newAuthLab(t)
			l.put("v0", old)
			l.put("v1", base)
			l.put("v2", target)
			rep := l.migrate(AuthPolicy{AllowDelta: true, NoZN7: true, MaxDepth: 2, Order: "oldest", MinSaving: .01, PriceCurrentStorage: raw})
			if rep.Admitted == 0 {
				t.Fatalf("migrate did not publish a delta: %+v", rep)
			}
			l.close()
			l.open()
			l.verifyOK("clean-count")
			creds := Credentials{AccessKeyID: "audit", SecretAccessKey: "audit-secret"}
			const region = "us-east-1"
			ts := httptest.NewServer(NewServer(l.s, creds, region))
			defer ts.Close()
			for k, v := range l.want {
				got := getSyncObjectBytes(t, ts, creds, region, "b", k)
				if !bytes.Equal(got, v) {
					t.Fatal("signed post-reopen body differs")
				}
			}
		})
	}
	t.Log("MA3496 exact: signed native counted and raw pricing publish and reopen")
}

func TestMA3496PieceBoundaryCosts(t *testing.T) {
	for _, n := range []int{4096, xdPieceSize - 1, xdPieceSize} {
		for shape := range 3 {
			data := genRandomBytes(int64(349604+shape), n)
			switch shape {
			case 1:
				copy(data[len(data)/2:], data[:len(data)/2])
			case 2:
				for i := range data {
					data[i] = byte(i % 61)
				}
			}
			want, _ := newPackCompressor().encode(data)
			expected := len(want)
			rounds, reps := 5, 10
			if os.Getenv("MA3496_RACE") == "1" {
				rounds, reps = 2, 3
			}
			for r := 0; r < rounds; r++ {
				for _, arm := range []int{r % 2, 1 - r%2} {
					now := time.Now()
					sum := 0
					for i := 0; i < reps; i++ {
						if arm == 0 {
							b, _ := newPackCompressor().encode(data)
							sum += len(b)
						} else {
							sum += int(packPriceLen(data))
						}
					}
					ns := time.Since(now).Nanoseconds()
					if sum != expected*reps {
						t.Fatal("piece boundary price differs")
					}
					t.Logf("MA3496 piece n=%d shape=%d r=%d mode=%d ns=%d raw=%t", n, shape, r, arm, ns, expected == n)
				}
			}
		}
	}
}
