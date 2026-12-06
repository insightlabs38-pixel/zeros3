package main

import (
	"bytes"
	"crypto/sha256"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"unsafe"
)

type ma105Tape struct {
	Space     [repDXnumSpaces]int
	Delta     int
	MaxOffset int64
}

func ma105Slots(t testing.TB, b []byte) ma105Tape {
	t.Helper()
	r := bytes.NewReader(b)
	f, err := repDXParse(r, int64(len(b)), repDXLimits{})
	if err != nil {
		t.Fatal(err)
	}
	var tape ma105Tape
	f.Lim.MaxSlots = 4 << 20
	i := 0
	_, err = repDXWalkAtVisit(f, r, repDXWalkOpts{Offsets: true, Debug: true}, func(s repDXSlot) error {
		tape.Space[s.Space]++
		tape.MaxOffset = max(tape.MaxOffset, s.Off)
		if s.Enc == repDXEncDelta {
			tape.Delta++
			if s.Prev >= int32(i) {
				t.Fatalf("noncausal previous slot %v", s)
			}
		}
		i++
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return tape
}

func TestMA105ReplayContract(t *testing.T) {
	stale := errors.New("component callback interrupted")
	for _, path := range ma100Files(t) {
		if !strings.HasSuffix(path, ".dex") {
			continue
		}
		raw, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		name := filepath.Base(path)
		meta, components, err := ma100Managed(name, raw, t.TempDir(), 0, 12)
		if err != nil {
			t.Fatal(err)
		}
		tape := ma105Slots(t, raw)
		for _, stop := range []int{-1, 0, len(components) / 2, len(components), len(components) + len(components)/2, 2*len(components) - 1} {
			ids := make([]int, 0, 2*len(components))
			var scratch []byte
			z, err := repDXDecodeFrom(meta, len(components), func(i int) ([]byte, error) {
				ids = append(ids, i)
				if len(ids)-1 == stop {
					return nil, stale
				}
				b := components[i]
				scratch = append(scratch[:0], b...)
				return scratch, nil
			})
			exp := make([]int, 0, 2*len(components))
			for i := 0; i < 2*len(components); i++ {
				exp = append(exp, i%len(components))
				if i == stop {
					break
				}
			}
			if !slices.Equal(ids, exp) {
				t.Fatalf("%v fetch order mismatch", name)
			}
			if stop < 0 {
				if err != nil || !bytes.Equal(z, raw) {
					t.Fatalf("%s replay fidelity %v", name, err)
				}
			} else if !errors.Is(err, stale) || z != nil {
				t.Fatalf("%s fetch error %d %v", name, stop, err)
			}
			t.Logf("contract\t%s\t%d\t%d\t%s\t%x", name, len(components), stop, fmt.Sprint(tape.Space, tape.Delta, tape.MaxOffset, unsafe.Sizeof(repDXSlot{})), sha256.Sum256(z))
		}
	}
}
