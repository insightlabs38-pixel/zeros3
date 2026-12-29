package main

import (
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"hash/crc32"
	"os"
	"path/filepath"
	"strings"
	"syscall"
)

type planTraceMember3626 struct {
	Name string
	Z    int
	Tomb bool
}
type planTraceSegment3626 struct {
	Name             string
	SHA              [32]byte
	Logical, Charged int64
	Members          []planTraceMember3626
}
type planTraceSnapshot3626 struct {
	Pass  int
	Files []planTraceSegment3626
}

// Actual healthy native on-disk generations after each completed pass,
// including superseded/tombstoned memberships and individual loose entries.
func planTraceSnapshotRead3626(root string, pass int) (planTraceSnapshot3626, error) {
	out := planTraceSnapshot3626{Pass: pass}
	dir := filepath.Join(root, rgPlanCacheDir)
	entries, e := os.ReadDir(dir)
	if e != nil {
		return out, e
	}
	for _, f := range entries {
		name := f.Name()
		if len(name) != 65 || f.IsDir() {
			continue
		}
		b, e := os.ReadFile(filepath.Join(dir, name))
		if e != nil {
			return out, e
		}
		info, e := f.Info()
		if e != nil {
			return out, e
		}
		x := planTraceSegment3626{Name: name, SHA: sha256.Sum256(b), Logical: info.Size(), Charged: info.Size()}
		if st, ok := info.Sys().(*syscall.Stat_t); ok {
			x.Charged = max(x.Charged, st.Blocks*512)
		}
		if strings.HasPrefix(name, "B") {
			if len(b) < 8 || string(b[:4]) != rgPlanSmallMagic || crc32.Checksum(b[:len(b)-4], castagnoliTable) != binary.LittleEndian.Uint32(b[len(b)-4:]) {
				return out, fmt.Errorf("native segment integrity: %s", name)
			}
			for r := b[4 : len(b)-4]; len(r) > 0; {
				if len(r) < 37 {
					return out, fmt.Errorf("native segment prefix")
				}
				k := rgPlanName(r[0], [32]byte(r[1:33]))
				n := binary.LittleEndian.Uint32(r[33:37])
				r = r[37:]
				if n == rgPlanGone {
					x.Members = append(x.Members, planTraceMember3626{Name: k, Tomb: true})
					continue
				}
				if uint64(n) > uint64(len(r)) {
					return out, fmt.Errorf("native segment length")
				}
				x.Members = append(x.Members, planTraceMember3626{Name: k, Z: int(n)})
				r = r[n:]
			}
		} else {
			if len(b) < 45 || string(b[:4]) != rgPlanCacheMagic {
				continue
			}
			k := [32]byte(b[5:37])
			if rgPlanName(b[4], k) != name {
				return out, fmt.Errorf("loose identity")
			}
			z, ok := rgPlanCacheOpen(b, b[4], k)
			if !ok {
				return out, fmt.Errorf("loose integrity")
			}
			x.Members = append(x.Members, planTraceMember3626{Name: name, Z: len(z)})
		}
		out.Files = append(out.Files, x)
	}
	return out, nil
}
