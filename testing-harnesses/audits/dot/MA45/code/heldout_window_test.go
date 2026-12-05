package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"math/rand"
	"os"
	"path/filepath"
	"testing"
)

func TestMA45HeldoutWindow(t *testing.T) {
	fixture := os.Getenv("MA45_FIXTURES")
	if fixture == "" {
		t.Fatal("set MA45_FIXTURES to the verified MA41 fixture directory")
	}
	read := func(n string) []byte {
		p, e := os.ReadFile(filepath.Join(fixture, n))
		if e != nil {
			t.Fatal(e)
		}
		return p
	}
	a, b := df25Reloc(456712, 806813)
	for _, scene := range []struct {
		name         string
		base, target []byte
	}{
		{"lua-releases", read("lua.tar"), read("lua-next.tar")},
		{"reloc-residual", a, b},
	} {
		for _, coded := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/coded=%t", scene.name, coded), func(t *testing.T) {
				wire, wp := df30Encode(t, scene.base, scene.target, coded, coded)
				wr, e := dwDcoreOpenWRecord(bytes.NewReader(wire), int64(len(wire)))
				if e != nil {
					t.Fatal(e)
				}
				var residual, nonres int
				for f := range wr.Frames() {
					d, e := wr.segments(f)
					if e != nil {
						t.Fatal(e)
					}
					for _, sg := range d {
						if wr.coded && sg.mode&xdModeResid != 0 {
							residual++
						} else {
							nonres++
						}
					}
				}
				if scene.name == "reloc-residual" && coded && residual == 0 {
					t.Fatal("control lacks a real residual segment")
				}
				if !coded && residual != 0 {
					t.Fatal("unexpected residual in uncoded control")
				}
				base := &ma45Body{data: scene.base}
				rec := &authRecord{SHA: sha256.Sum256(scene.target), Size: int64(len(scene.target)), Gen: 1}
				wb := authWinBody{c: &authCtx{ranged: true}, rec: rec, wr: wr, base: base, bases: []authBody{base}, wp: wp, off: -1}
				r := rand.New(rand.NewSource(451787))
				h := sha256.New()
				for i := 0; i < 185; i++ {
					off := r.Intn(len(scene.target))
					if i%4 == 0 {
						off = max(0, int(wr.tstart[i%wr.Frames()])-7)
					}
					width := min(len(scene.target)-off, []int{1, 4 << 10, 64 << 10, len(scene.target)}[i%4])
					end := off + width
					got := make([]byte, width)
					n, e := wb.ReadAt(got, int64(off))
					if e != nil || n != width || !bytes.Equal(got, scene.target[off:end]) {
						t.Fatalf("off=%d end=%d n=%d err=%v", off, end, n, e)
					}
					h.Write(got)
				}
				var whole = make([]byte, len(scene.target))
				if n, e := wb.ReadAt(whole, 0); e != nil || n != len(whole) || !bytes.Equal(whole, scene.target) {
					t.Fatalf("whole: %d %v", n, e)
				}
				t.Logf("MA45HELDOUT name=%s coded=%t checks=185 residual=%d plain=%d wire=%x ranges=%x", scene.name, coded, residual, nonres, sha256.Sum256(wire), h.Sum(nil))
			})
		}
	}
}
