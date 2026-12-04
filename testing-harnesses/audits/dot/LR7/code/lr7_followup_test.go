package main

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

func TestLR7Controls(t *testing.T) {
	fmt.Println("CHECK,corpus,profile,mode,copyWire,victimRead,byteEpoch,peak,packEpoch,newFanout,newWire,retired,graphSHA")
	for _, name := range []string{"engine-dev", "compiler-elf", "timezone-crosscheck", "parquet-plain"} {
		data, err := os.ReadFile(filepath.Join("input", name))
		if err != nil || len(data) == 0 {
			t.Fatalf("input %s: %v", name, err)
		}
		for profile := 0; profile < 2; profile++ {
			tr := lr7Build(t, data, profile)
			for _, mode := range []string{"arrival", "policy", "policy-sort", "oracle-band", "shuffled"} {
				s := lr7Sim(t, tr, mode, 512<<10, 50, false)
				fmt.Printf("CHECK,%s,%d,%s,%d,%d,%d,%d,%d,%d,%d,%d,%x\n", name, profile, mode, s.copyWire, s.victimRead, s.byteEpoch, s.peak, s.packEpoch, s.newFanout, s.newWire, s.retire, tr.graphSHA)
			}
		}
	}
}
