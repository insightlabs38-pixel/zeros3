package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"syscall"
	"testing"
	"time"
)

func backupRow1110(line []byte) (l backupInventoryLine, err error) {
	a, rest, ok1 := bytes.Cut(line, []byte(" "))
	sz, path, ok2 := bytes.Cut(rest, []byte(" "))
	size, ok3 := parseBackupInventorySize(sz)
	l.dir = bytes.Equal(a, []byte("dir"))
	if !ok1 || !ok2 || !ok3 || (l.dir && size != 0) || (!l.dir && !parseBackupInventoryDigest(a, &l.sum)) || !inventoryPathOK(path) {
		return l, fmt.Errorf("invalid inventory row")
	}
	l.size, l.path = size, string(path)
	return l, nil
}
func backupOffset1110(raw []byte, expected [32]byte) ([]uint32, error) {
	if uint64(len(raw)) > uint64(^uint32(0)) || sha256.Sum256(raw) != expected || !bytes.HasPrefix(raw, []byte(backupInventoryHeader)) {
		return nil, fmt.Errorf("inventory identity")
	}
	var out []uint32
	prev := ""
	for off := len(backupInventoryHeader); off < len(raw); {
		n := bytes.IndexByte(raw[off:], '\n')
		if n < 0 {
			return nil, fmt.Errorf("truncated row")
		}
		l, e := backupRow1110(raw[off : off+n])
		if e != nil || prev != "" && backupPathCompare(prev, l.path) >= 0 {
			return nil, fmt.Errorf("invalid ordered row")
		}
		prev = l.path
		out = append(out, uint32(off))
		off += n + 1
	}
	return out, nil
}
func lookup1110(raw []byte, offsets []uint32, key string, step int) (backupInventoryLine, bool, error) {
	row := func(i int) (backupInventoryLine, error) {
		off := int(offsets[i])
		n := bytes.IndexByte(raw[off:], '\n')
		if n < 0 {
			return backupInventoryLine{}, fmt.Errorf("row ends")
		}
		return backupRow1110(raw[off : off+n])
	}
	var err error
	i := sort.Search(len(offsets), func(i int) bool {
		l, e := row(i)
		if e != nil {
			err = e
			return true
		}
		return backupPathCompare(l.path, key) >= 0
	})
	if err != nil {
		return backupInventoryLine{}, false, err
	}
	if step == 1 {
		if i == len(offsets) {
			return backupInventoryLine{}, false, nil
		}
		l, e := row(i)
		return l, e == nil && l.path == key, e
	}
	if i > 0 {
		i--
	}
	if i == len(offsets) {
		return backupInventoryLine{}, false, nil
	}
	off := int(offsets[i])
	for n := 0; off < len(raw) && n <= step; n++ {
		length := bytes.IndexByte(raw[off:], '\n')
		if length < 0 {
			return backupInventoryLine{}, false, fmt.Errorf("row ends")
		}
		l, e := backupRow1110(raw[off : off+length])
		if e != nil {
			return l, false, e
		}
		c := backupPathCompare(l.path, key)
		if c >= 0 {
			return l, c == 0, nil
		}
		off += length + 1
	}
	return backupInventoryLine{}, false, nil
}

// Fully verified immutable bytes: comparison reads path only; decode selected exact row once.
func lookupPath1110(raw []byte, offsets []uint32, key string, step int) (backupInventoryLine, bool, error) {
	lineAt := func(off int) ([]byte, []byte, error) {
		if off < 0 || off >= len(raw) {
			return nil, nil, fmt.Errorf("offset")
		}
		n := bytes.IndexByte(raw[off:], '\n')
		if n < 0 {
			return nil, nil, fmt.Errorf("row ends")
		}
		line := raw[off : off+n]
		_, rest, ok := bytes.Cut(line, []byte(" "))
		_, path, ok2 := bytes.Cut(rest, []byte(" "))
		if !ok || !ok2 {
			return nil, nil, fmt.Errorf("row framing")
		}
		return line, path, nil
	}
	var err error
	i := sort.Search(len(offsets), func(i int) bool {
		_, path, e := lineAt(int(offsets[i]))
		if e != nil {
			err = e
			return true
		}
		return inventoryPathCompare(path, []byte(key)) >= 0
	})
	if err != nil {
		return backupInventoryLine{}, false, err
	}
	if step == 1 {
		if i == len(offsets) {
			return backupInventoryLine{}, false, nil
		}
		line, path, e := lineAt(int(offsets[i]))
		if e != nil || !bytes.Equal(path, []byte(key)) {
			return backupInventoryLine{}, false, e
		}
		l, e := backupRow1110(line)
		return l, e == nil, e
	}
	if i > 0 {
		i--
	}
	if i == len(offsets) {
		return backupInventoryLine{}, false, nil
	}
	off := int(offsets[i])
	for n := 0; off < len(raw) && n <= step; n++ {
		line, path, e := lineAt(off)
		if e != nil {
			return backupInventoryLine{}, false, e
		}
		c := inventoryPathCompare(path, []byte(key))
		if c > 0 {
			return backupInventoryLine{}, false, nil
		}
		if c == 0 {
			l, e := backupRow1110(line)
			return l, e == nil, e
		}
		off += len(line) + 1
	}
	return backupInventoryLine{}, false, nil
}

// Reference admission verifies exact source and index geometry, not merely a self-hash.
func checkSide1110(side, raw []byte, expected [32]byte) ([]uint32, int, error) {
	magic := []byte("DOT-OWNED-INDEX-v1\x00")
	if len(side) < len(magic)+32+8+4+4+32 || !bytes.HasPrefix(side, magic) {
		return nil, 0, fmt.Errorf("sidecar header")
	}
	body := side[:len(side)-32]
	h := sha256.Sum256(body)
	if !bytes.Equal(h[:], side[len(body):]) {
		return nil, 0, fmt.Errorf("sidecar digest")
	}
	p := body[len(magic):]
	if !bytes.Equal(p[:32], expected[:]) || binary.LittleEndian.Uint64(p[32:40]) != uint64(len(raw)) {
		return nil, 0, fmt.Errorf("source identity")
	}
	step := int(binary.LittleEndian.Uint32(p[40:44]))
	n := uint64(binary.LittleEndian.Uint32(p[44:48]))
	if (step != 1 && step != 32) || n*4 != uint64(len(p)-48) {
		return nil, 0, fmt.Errorf("sidecar geometry")
	}
	full, e := backupOffset1110(raw, expected)
	if e != nil {
		return nil, 0, e
	}
	if n != uint64((len(full)+step-1)/step) {
		return nil, 0, fmt.Errorf("sidecar count")
	}
	out := make([]uint32, int(n))
	for i := range out {
		out[i] = binary.LittleEndian.Uint32(p[48+i*4:])
		if out[i] != full[i*step] {
			return nil, 0, fmt.Errorf("sidecar position")
		}
	}
	return out, step, nil
}

type mph1110 struct {
	g     []int32
	slots []uint32
}

func mix1110(x uint64) uint64 {
	x ^= x >> 30
	x *= 0xbf58476d1ce4e5b9
	x ^= x >> 27
	x *= 0x94d049bb133111eb
	return x ^ (x >> 31)
}
func hash1110(path string) (uint64, uint64) {
	h := sha256.Sum256([]byte(path))
	return binary.LittleEndian.Uint64(h[:8]), binary.LittleEndian.Uint64(h[8:16])
}
func slot1110(h uint64, d int32, n int) int {
	return int(mix1110(h^uint64(d)*0x9e3779b97f4a7c15) % uint64(n))
}
func makeMPH1110(paths []string, offsets []uint32) (mph1110, error) {
	n := len(paths)
	if n == 0 || n != len(offsets) || uint64(n) > uint64(1<<31-1) {
		return mph1110{}, fmt.Errorf("MPH geometry")
	}
	nb := max(1, n/4)
	buckets := make([][]int, nb)
	keys := make([]uint64, n)
	for i, path := range paths {
		h, k := hash1110(path)
		j := int(h % uint64(nb))
		buckets[j] = append(buckets[j], i)
		keys[i] = k
	}
	order := make([]int, nb)
	for i := range order {
		order[i] = i
	}
	sort.SliceStable(order, func(i, j int) bool { return len(buckets[order[i]]) > len(buckets[order[j]]) })
	m := mph1110{make([]int32, nb), make([]uint32, n)}
	used := make([]bool, n)
	for _, b := range order {
		rows := buckets[b]
		if len(rows) <= 1 {
			continue
		}
		positions := make([]int, len(rows))
		placed := false
		for d := int32(1); d <= 65536; d++ {
			ok := true
			for j, i := range rows {
				pos := slot1110(keys[i], d, n)
				if used[pos] {
					ok = false
					break
				}
				for k := 0; k < j; k++ {
					if positions[k] == pos {
						ok = false
						break
					}
				}
				if !ok {
					break
				}
				positions[j] = pos
			}
			if !ok {
				continue
			}
			m.g[b] = d
			for j, pos := range positions {
				used[pos] = true
				m.slots[pos] = offsets[rows[j]]
			}
			placed = true
			break
		}
		if !placed {
			return mph1110{}, fmt.Errorf("bounded displacement failed")
		}
	}
	free := 0
	for _, b := range order {
		rows := buckets[b]
		if len(rows) != 1 {
			continue
		}
		for free < n && used[free] {
			free++
		}
		if free == n {
			return mph1110{}, fmt.Errorf("no free slot")
		}
		m.g[b] = -int32(free + 1)
		used[free] = true
		m.slots[free] = offsets[rows[0]]
	}
	return m, nil
}
func (m mph1110) lookup(raw []byte, key string) (backupInventoryLine, bool, error) {
	h, k := hash1110(key)
	d := m.g[int(h%uint64(len(m.g)))]
	if d == 0 {
		return backupInventoryLine{}, false, nil
	}
	var pos int
	if d < 0 {
		pos = int(-d - 1)
	} else {
		pos = slot1110(k, d, len(m.slots))
	}
	off := int(m.slots[pos])
	if off < 0 || off >= len(raw) {
		return backupInventoryLine{}, false, fmt.Errorf("offset")
	}
	n := bytes.IndexByte(raw[off:], '\n')
	if n < 0 {
		return backupInventoryLine{}, false, fmt.Errorf("row ends")
	}
	line := raw[off : off+n]
	_, rest, ok := bytes.Cut(line, []byte(" "))
	_, path, ok2 := bytes.Cut(rest, []byte(" "))
	if !ok || !ok2 {
		return backupInventoryLine{}, false, fmt.Errorf("row framing")
	}
	if !bytes.Equal(path, []byte(key)) {
		return backupInventoryLine{}, false, nil
	}
	l, e := backupRow1110(line)
	return l, e == nil, e
}
func TestBacklogBackupOffset1110(t *testing.T) {
	w := os.Getenv("ZEROS3_BACKLOG_1110_ROOT")
	src, e := os.ReadFile(filepath.Join(w, "wholetrace47/corpus/6a8f18084021014b79f5b379c56c77554baa746e.go.txt"))
	if e != nil {
		t.Fatal(e)
	}
	old := smallObjectSegments
	smallObjectSegments = false
	defer func() { smallObjectSegments = old }()
	for _, count := range []int{32, 512, 2048} {
		t.Run(fmt.Sprint(count), func(t *testing.T) {
			root := t.TempDir()
			source := filepath.Join(root, "source")
			s, e := OpenStore(source)
			if e != nil {
				t.Fatal(e)
			}
			if e = s.CreateBucket("b"); e != nil {
				t.Fatal(e)
			}
			for i := 0; i < count; i++ {
				off := (i * 977) % (len(src) - 1024)
				if _, e = s.PutObject("b", fmt.Sprintf("path/%05d", i), src[off:off+1024], "", nil); e != nil {
					t.Fatal(e)
				}
			}
			if e = s.Close(); e != nil {
				t.Fatal(e)
			}
			artifact := filepath.Join(root, "artifact")
			image := filepath.Join(artifact, backupImageDir)
			var inv bytes.Buffer
			inv.WriteString(backupInventoryHeader)
			if _, e = captureStore(source, image, &inv, nil, nil); e != nil {
				t.Fatal(e)
			}
			file := filepath.Join(artifact, backupInventoryName)
			raw := inv.Bytes()
			sum := sha256.Sum256(raw)
			if e = os.WriteFile(file, raw, 0644); e != nil {
				t.Fatal(e)
			}
			imageProofStart := time.Now()
			if e = checkBackupImage(artifact, hex.EncodeToString(sum[:]), int64(len(raw)), nil); e != nil {
				t.Fatal(e)
			}
			t.Logf("backupoffset1110 count=%d native_full_image_verify_ns=%d", count, time.Since(imageProofStart).Nanoseconds())
			startProof := time.Now()
			for i := 0; i < 32; i++ {
				v, n, e := readBackupInventory(file, nil)
				if e != nil || v != sum || n != int64(len(raw)) {
					t.Fatal("full inventory recheck", e)
				}
			}
			t.Logf("backupoffset1110 count=%d native_inventory_proof_ops=32 wall_ns=%d", count, time.Since(startProof).Nanoseconds())
			var mapBefore, mapAfter, offsetBefore, offsetAfter, mphBefore, mphAfter runtime.MemStats
			runtime.ReadMemStats(&mapBefore)
			at := time.Now()
			byPath := map[string]backupInventoryLine{}
			var paths []string
			h, size, e := readBackupInventory(file, func(l backupInventoryLine) error { byPath[l.path] = l; paths = append(paths, l.path); return nil })
			mapNS := time.Since(at)
			runtime.ReadMemStats(&mapAfter)
			if e != nil || h != sum || size != int64(len(raw)) {
				t.Fatal("native inventory", e)
			}
			runtime.ReadMemStats(&offsetBefore)
			at = time.Now()
			full, e := backupOffset1110(raw, sum)
			fullNS := time.Since(at)
			runtime.ReadMemStats(&offsetAfter)
			if e != nil || len(full) != len(paths) {
				t.Fatal("index", e)
			}
			sparse := []uint32{}
			for i := 0; i < len(full); i += 32 {
				sparse = append(sparse, full[i])
			}
			for _, idx := range []struct {
				name string
				step int
				offs []uint32
			}{{"full", 1, full}, {"stride32", 32, sparse}} {
				side := append([]byte("DOT-OWNED-INDEX-v1\x00"), sum[:]...)
				side = binary.LittleEndian.AppendUint64(side, uint64(len(raw)))
				side = binary.LittleEndian.AppendUint32(side, uint32(idx.step))
				side = binary.LittleEndian.AppendUint32(side, uint32(len(idx.offs)))
				for _, off := range idx.offs {
					side = binary.LittleEndian.AppendUint32(side, off)
				}
				sideSum := sha256.Sum256(side)
				side = append(side, sideSum[:]...)
				path := filepath.Join(root, idx.name+".side")
				if e = os.WriteFile(path, side, 0600); e != nil {
					t.Fatal(e)
				}
				round, e := os.ReadFile(path)
				if e != nil || !bytes.Equal(round, side) {
					t.Fatal("sidecar exact", e)
				}
				at := time.Now()
				reopened, step, e := checkSide1110(round, raw, sum)
				recheck := time.Since(at)
				if e != nil || step != idx.step || len(reopened) != len(idx.offs) {
					t.Fatal("verified sidecar reopen", e)
				}
				if _, _, e = checkSide1110(round[:len(round)-1], raw, sum); e == nil {
					t.Fatal("truncated sidecar accepted")
				}
				if len(idx.offs) > 0 {
					wrong := bytes.Clone(round)
					pos := len("DOT-OWNED-INDEX-v1\x00") + 48
					wrong[pos] ^= 1
					h := sha256.Sum256(wrong[:len(wrong)-32])
					copy(wrong[len(wrong)-32:], h[:])
					if _, _, e = checkSide1110(wrong, raw, sum); e == nil {
						t.Fatal("incorrect offset accepted")
					}
				}
				t.Logf("backupoffset1110 count=%d kind=%s side_revalidate_ns=%d", count, idx.name, recheck.Nanoseconds())
				fi, e := os.Stat(path)
				if e != nil {
					t.Fatal(e)
				}
				t.Logf("backupoffset1110 count=%d rows=%d inventory_bytes=%d map_build_ns=%d offset_build_ns=%d map_build_alloc=%d offset_build_alloc=%d kind=%s offsets=%d side_bytes=%d allocated=%d", count, len(paths), len(raw), mapNS.Nanoseconds(), fullNS.Nanoseconds(), mapAfter.TotalAlloc-mapBefore.TotalAlloc, offsetAfter.TotalAlloc-offsetBefore.TotalAlloc, idx.name, len(idx.offs), len(side), fi.Sys().(*syscall.Stat_t).Blocks*512)
			}
			// Bounded deterministic displacement layout, inspired by immutable full-path indexing.
			runtime.ReadMemStats(&mphBefore)
			at = time.Now()
			mph, e := makeMPH1110(paths, full)
			mphBuild := time.Since(at)
			runtime.ReadMemStats(&mphAfter)
			if e != nil {
				t.Fatal(e)
			}
			serial := append([]byte("DOT-MPH-REF-1\x00"), sum[:]...)
			serial = binary.LittleEndian.AppendUint64(serial, uint64(len(raw)))
			serial = binary.LittleEndian.AppendUint32(serial, uint32(len(mph.g)))
			serial = binary.LittleEndian.AppendUint32(serial, uint32(len(mph.slots)))
			for _, d := range mph.g {
				serial = binary.LittleEndian.AppendUint32(serial, uint32(d))
			}
			for _, off := range mph.slots {
				serial = binary.LittleEndian.AppendUint32(serial, off)
			}
			hd := sha256.Sum256(serial)
			serial = append(serial, hd[:]...)
			mpath := filepath.Join(root, "mph.side")
			if e = os.WriteFile(mpath, serial, 0600); e != nil {
				t.Fatal(e)
			}
			rr, e := os.ReadFile(mpath)
			if e != nil || !bytes.Equal(rr, serial) {
				t.Fatal("MPH serialization", e)
			}
			mfi, e := os.Stat(mpath)
			if e != nil {
				t.Fatal(e)
			}
			for _, key := range paths {
				l, ok, e := mph.lookup(raw, key)
				if e != nil || !ok || l != byPath[key] {
					t.Fatal("MPH exact key", key, e)
				}
			}
			t.Logf("backupoffset1110 count=%d kind=mph rows=%d buckets=%d build_ns=%d build_alloc=%d side_bytes=%d allocated=%d", count, len(paths), len(mph.g), mphBuild.Nanoseconds(), mphAfter.TotalAlloc-mphBefore.TotalAlloc, len(serial), mfi.Sys().(*syscall.Stat_t).Blocks*512)
			// All existing exact keys and absent neighbors checked; no partial proof or untrusted reuse.
			queries := []string{"!missing", "zzzz-absent"}
			for i, p := range paths {
				if i%3 == 0 {
					queries = append(queries, p, p+"-absent")
				}
			}
			for _, p := range paths {
				for _, c := range []struct {
					step int
					offs []uint32
				}{{1, full}, {32, sparse}} {
					l, ok, e := lookup1110(raw, c.offs, p, c.step)
					if e != nil || !ok || l != byPath[p] {
						t.Fatal("existing exact", p, e)
					}
				}
			}
			for trial := 0; trial < 4; trial++ {
				for j := 0; j < 6; j++ {
					mode := (j + trial) % 6
					runtime.GC()
					var a, b runtime.MemStats
					runtime.ReadMemStats(&a)
					at = time.Now()
					for i := 0; i < 4096; i++ {
						p := queries[(i*37)%len(queries)]
						want, wok := byPath[p]
						var got backupInventoryLine
						var ok bool
						var e error
						switch mode {
						case 0:
							got, ok = byPath[p]
						case 1:
							got, ok, e = lookup1110(raw, full, p, 1)
						case 2:
							got, ok, e = lookup1110(raw, sparse, p, 32)
						case 3:
							got, ok, e = lookupPath1110(raw, full, p, 1)
						case 4:
							got, ok, e = lookupPath1110(raw, sparse, p, 32)
						case 5:
							got, ok, e = mph.lookup(raw, p)
						}
						if e != nil || ok != wok || ok && got != want {
							t.Fatal("query exact", p, ok, wok, e)
						}
					}
					elapsed := time.Since(at)
					runtime.ReadMemStats(&b)
					t.Logf("backupoffset1110 count=%d trial=%d mode=%d lookup_ops=4096 wall_ns=%d alloc=%d", count, trial, mode, elapsed.Nanoseconds(), b.TotalAlloc-a.TotalAlloc)
				}
			}
			// Repeated native full inventory checks are the cold baseline (not one-shot index advice).
			at = time.Now()
			for i := 0; i < 32; i++ {
				p := queries[i%len(queries)]
				want, wok := byPath[p]
				var got backupInventoryLine
				var ok bool
				h, n, e := readBackupInventory(file, func(l backupInventoryLine) error {
					if l.path == p {
						got, ok = l, true
					}
					return nil
				})
				if e != nil || h != sum || n != size || ok != wok || ok && got != want {
					t.Fatal("stream exact", e)
				}
			}
			t.Logf("backupoffset1110 count=%d native_stream_ops=32 wall_ns=%d", count, time.Since(at).Nanoseconds())
			recovered, e := OpenStore(image)
			if e != nil {
				t.Fatal(e)
			}
			defer recovered.Close()
			v, e := recovered.Verify(true)
			if e != nil || !v.OK() {
				t.Fatal("native deep", v, e)
			}
		})
	}
}
