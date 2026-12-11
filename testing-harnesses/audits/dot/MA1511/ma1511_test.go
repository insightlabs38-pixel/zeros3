package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"testing"
	"time"
)

// Test-only adjacent raw-record co-read. The bounded scratch goes through
// the same whole-body hash before the same independent raw record and
// covered-block checks. No sidecar is returned before all proofs succeed.
func ma1511Group(f io.ReaderAt, size int64, id string, objectOffset int64, target int) ([]byte, int, error) {
	entries, bodySHA, e := readPackLayout(f, size)
	if e != nil {
		return nil, 0, e
	}
	if !ma1506Worthy(entries, size) {
		return nil, 0, fmt.Errorf("requires qualified raw fixture")
	}
	h := sha256.New()
	rawLog := remoteRawBlockLog
	bs := uint32(1) << rawLog
	align := (-objectOffset) & int64(bs-1)
	head := []byte(remoteReadIndexMagic)
	head = append(head, remoteReadIndexVersion, rawLog, 0, 0, 0, 0, 0, 0)
	head = binary.LittleEndian.AppendUint32(head, uint32(align))
	cursor, bodyEnd := int64(0), size-packFooterSize
	var content, buf []byte
	indexed, peak := 0, 0
	for lo := 0; lo < len(entries); {
		hi := lo + 1
		for hi < len(entries) && int64(entries[hi].off)+int64(entries[hi].stored)-cursor <= int64(target) {
			hi++
		}
		final := entries[hi-1]
		end := int64(final.off) + int64(final.stored)
		if end > bodyEnd || end < cursor {
			return nil, 0, fmt.Errorf("unexpected group end")
		}
		n := int(end - cursor)
		buf = slices.Grow(buf[:0], n)[:n]
		peak = max(peak, cap(buf))
		if _, e = f.ReadAt(buf, cursor); e != nil {
			return nil, 0, e
		}
		h.Write(buf)
		for i := lo; i < hi; i++ {
			r := entries[i]
			if r.logical <= bs {
				continue
			}
			off := int64(r.off)
			a, z := off-cursor, off-cursor+int64(r.stored)
			if a < 0 || z > int64(len(buf)) {
				return nil, 0, fmt.Errorf("unexpected record geometry")
			}
			raw := buf[a:z]
			if sha256.Sum256(raw) != r.sha {
				return nil, 0, fmt.Errorf("raw record proof differs")
			}
			g, count := rawGrid(off, int64(r.logical), align, rawLog)
			start := len(content)
			for k := range count {
				lo, hi := int64(0), g-off
				if k > 0 {
					lo, hi = hi+(k-1)<<rawLog, hi+k<<rawLog
				}
				sum := sha256.Sum256(raw[lo:min(int64(r.logical), hi)])
				content = append(content, sum[:]...)
			}
			head = binary.LittleEndian.AppendUint64(head, r.off)
			head = append(head, remoteReadRaw, 0, 0, 0)
			head = binary.LittleEndian.AppendUint32(head, uint32(len(content)-start))
			indexed++
		}
		cursor = end
		lo = hi
	}
	if _, e = io.Copy(h, io.NewSectionReader(f, cursor, bodyEnd-cursor)); e != nil {
		return nil, 0, e
	}
	result := h.Sum(nil)
	if !bytes.Equal(result, bodySHA[:]) || hex.EncodeToString(result) != id {
		return nil, 0, fmt.Errorf("full source hash differs")
	}
	if indexed == 0 {
		return nil, peak, nil
	}
	binary.LittleEndian.PutUint32(head[8:12], uint32(indexed))
	return append(head, content...), peak, nil
}
func TestMA1511GroupRawProof(t *testing.T) {
	for _, name := range []string{"git-2.51.3.tar.xz", "ffmpeg-7.1.6.tar.xz"} {
		p := filepath.Join(os.Getenv("MA1510_CORPUS"), name)
		data, e := os.ReadFile(p)
		mustOK(t, e)
		f, size, id := ma1506Pack(t, data, "large")
		ma1506Enable = false
		ref, e := buildRemoteReadIndex(f, size, id, 61116)
		mustOK(t, e)
		options := []int{0, 1, 256 << 10, 512 << 10, 1 << 20}
		for step := 0; step < 5; step++ {
			for j := 0; j < 5; j++ {
				arm := options[(step+j)%5]
				ma1506Enable = arm == 1
				_, e := io.Copy(io.Discard, io.NewSectionReader(f, 0, size))
				mustOK(t, e)
				runtime.GC()
				r := ma1502Meter{from: f}
				startCPU := ma1504CPU(t)
				st := time.Now()
				var got []byte
				peak := 0
				if arm <= 1 {
					got, e = buildRemoteReadIndex(&r, size, id, 61116)
				} else {
					got, peak, e = ma1511Group(&r, size, id, 61116, arm)
				}
				elapsed, cpu := time.Since(st).Nanoseconds(), ma1504CPU(t)-startCPU
				if e != nil || !bytes.Equal(got, ref) {
					t.Fatal("grouped sidecar or checksum differs", name, arm, e)
				}
				t.Logf("MA1511 exact fixture=%s pair=%d target=%d elapsed_ns=%d cpu_ns=%d bytes=%d calls=%d group_scratch=%d", name, step, arm, elapsed, cpu, r.bytes, r.calls, peak)
			}
		}
		mustOK(t, f.Close())
	}
	ma1506Enable = false
}
