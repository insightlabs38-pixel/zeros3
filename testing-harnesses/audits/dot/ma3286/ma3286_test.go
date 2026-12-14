package main

import (
	"fmt"
	"testing"
	"time"
)

func TestMA3286CounterbalancedReplays(t *testing.T) {
	for _, shape := range []string{"serial", "spread", "unique-spread"} {
		for _, delay := range []time.Duration{0, 8 * time.Millisecond} {
			for round := range 5 {
				seq := [3]int{round % 3, (round + 1) % 3, (round + 2) % 3}
				for _, arm := range seq {
					t.Run(fmt.Sprintf("%s/%s/r%d/a%d", shape, delay, round, arm), func(t *testing.T) {
						ma3284Replay(t, shape, delay, arm == 1)
						t.Logf("MA3286 paired round=%d arm=%d shape=%s delay_ms=%d", round, arm, shape, delay.Milliseconds())
					})
				}
			}
		}
	}
}
