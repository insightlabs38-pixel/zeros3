package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestMA109OpaqueTrace(t *testing.T) {
	for _, path := range ma100Files(t) {
		if !strings.HasSuffix(path, ".dex") {
			continue
		}
		raw, e := os.ReadFile(path)
		if e != nil {
			t.Fatal(e)
		}
		f, e := repDXParse(bytes.NewReader(raw), int64(len(raw)), repDXLimits{})
		if e != nil {
			t.Fatal(e)
		}
		f.Lim.MaxSlots = 4 << 20
		for _, stop := range []int{0, 1, 4, 32, 128} {
			r := &ma109Reader{r: bytes.NewReader(raw), trace: sha256.New(), stop: stop}
			h := sha256.New()
			events := 0
			w, e := repDXWalkAtVisit(f, r, repDXWalkOpts{Offsets: true, Debug: false}, func(v repDXSlot) error {
				var b [16]byte
				binary.LittleEndian.PutUint64(b[:8], uint64(v.Off))
				binary.LittleEndian.PutUint32(b[8:12], v.Val)
				b[12], b[13], b[14], b[15] = v.Len, uint8(v.Space), uint8(v.Cls), uint8(v.Kind)
				_, _ = h.Write(b[:])
				events++
				return nil
			})
			if w != nil {
				for _, x := range w.Items {
					var a [18]byte
					binary.LittleEndian.PutUint16(a[:2], x.Type)
					binary.LittleEndian.PutUint64(a[2:10], uint64(x.Off))
					binary.LittleEndian.PutUint64(a[10:18], uint64(x.Len))
					_, _ = h.Write(a[:])
				}
			}
			t.Logf("opaque109\t%s\t%d\t%d\t%d\t%x\t%x\t%v", filepath.Base(path), stop, r.count, events, r.trace.Sum(nil), h.Sum(nil), e)
		}
	}
}
