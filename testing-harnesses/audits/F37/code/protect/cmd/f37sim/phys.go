package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"math/rand/v2"
	"os"
	"path/filepath"
	"time"

	"f37/protect"
)

// runPhys is the physical check of the model: real pack bytes are encoded,
// real pack files are deleted from a disposable copy, rebuilt from the
// surviving packs and the parity alone, and compared with the originals.
// The engine's own deep verify of the rebuilt copy is run by the caller.
func runPhys(enc *json.Encoder) {
	if *srcDir == "" || *workDir == "" || *srcDir == *workDir {
		fail(fmt.Errorf("phys needs distinct -src and -work"))
	}
	m := model()
	l := protect.Build(m, protect.SchemeSpec{Arm: *physArm, Budget: *physB})
	path := func(dir string, u int) string { return filepath.Join(dir, "packs", m.Units[u].ID+".pack") }
	reader := func(dir string) protect.UnitReader {
		files := map[int]*os.File{}
		return func(u int, off int64, p []byte) error {
			f, ok := files[u]
			if !ok {
				var err error
				if f, err = os.Open(path(dir, u)); os.IsNotExist(err) && dir == *workDir {
					// a deleted pack reads as zeros: the decode may touch
					// its shard but must not depend on it (checked below by
					// comparing every rebuilt pack with the original)
					files[u] = nil
					clear(p)
					return nil
				} else if err != nil {
					return err
				}
				files[u] = f
			}
			if f == nil {
				clear(p)
				return nil
			}
			_, err := f.ReadAt(p, off)
			return err
		}
	}
	t0 := time.Now()
	par := make([][][]byte, len(l.Stripes))
	readSrc := reader(*srcDir)
	for si := range l.Stripes {
		p, err := protect.EncodeStripe(&l.Stripes[si], readSrc)
		if err != nil {
			fail(err)
		}
		par[si] = p
	}
	encMs := time.Since(t0).Seconds() * 1000
	r := rand.New(rand.NewPCG(*seed, 37))
	perm := r.Perm(len(m.Units))[:min(*lose, len(m.Units))]
	ls := protect.PackLoss(m, perm...)
	pred := protect.Evaluate(l, ls)
	var lostBytes int64
	for _, u := range perm {
		lostBytes += m.Units[u].Size
		if err := os.Remove(path(*workDir, u)); err != nil {
			fail(err)
		}
	}
	// rebuild into fresh files of the original size
	out := map[int]*os.File{}
	for _, u := range perm {
		f, err := os.OpenFile(path(*workDir, u)+".f37rebuild", os.O_CREATE|os.O_EXCL|os.O_RDWR, 0o644)
		if err != nil {
			fail(err)
		}
		if err := f.Truncate(m.Units[u].Size); err != nil {
			fail(err)
		}
		out[u] = f
	}
	readWork := reader(*workDir) // a read of a deleted pack fails: rebuild may not depend on it
	t1 := time.Now()
	var readBytes int64
	unrecovered := 0
	for si := range l.Stripes {
		lost := protect.ShardLoss(l, si, ls)
		any := false
		for _, x := range lost {
			any = any || len(x) > 0
		}
		if !any {
			continue
		}
		un, rb, err := protect.RepairStripe(&l.Stripes[si], lost, readWork, par[si][:], func(u int, off int64, p []byte) error {
			_, err := out[u].WriteAt(p, off)
			return err
		})
		if err != nil {
			fail(fmt.Errorf("stripe %d: %w", si, err))
		}
		readBytes += rb
		for _, x := range un {
			if len(x) > 0 {
				unrecovered++
			}
		}
	}
	repMs := time.Since(t1).Seconds() * 1000
	identical, differ := 0, 0
	for _, u := range perm {
		f := out[u]
		f.Sync()
		f.Close()
		got, _ := os.ReadFile(path(*workDir, u) + ".f37rebuild")
		want, err := os.ReadFile(path(*srcDir, u))
		if err != nil {
			fail(err)
		}
		if bytes.Equal(got, want) {
			identical++
			// install the rebuilt pack only when it is byte-identical
			if err := os.Rename(path(*workDir, u)+".f37rebuild", path(*workDir, u)); err != nil {
				fail(err)
			}
		} else {
			differ++
			os.Remove(path(*workDir, u) + ".f37rebuild")
		}
	}
	var predUnrec int64
	for _, ivs := range pred.Unrecovered {
		for _, iv := range ivs {
			predUnrec += iv.B - iv.A
		}
	}
	var parBytes int64
	for si := range par {
		for _, p := range par[si] {
			parBytes += int64(len(p))
		}
	}
	enc.Encode(map[string]any{"exp": "phys", "label": *label, "store": m.Inv.Name, "step": m.Inv.Step, "seed": *seed,
		"arm": *physArm, "budget": *physB, "layout": l.Name, "code": codeName(l), "lost_packs": len(perm), "lost_bytes": lostBytes,
		"parity_bytes": parBytes, "overhead": float64(parBytes) / float64(m.TotalBytes()),
		"predicted_unrecovered_bytes": predUnrec, "predicted_recovered_bytes": pred.Recovered, "unrecovered_shard_ranges": unrecovered,
		"rebuilt_identical": identical, "rebuilt_differ": differ, "repair_read_bytes": readBytes, "predicted_read_bytes": pred.ReadBytes,
		"encode_ms": encMs, "repair_ms": repMs})
}

func fail(err error) {
	fmt.Fprintln(os.Stderr, "f37sim:", err)
	os.Exit(1)
}
