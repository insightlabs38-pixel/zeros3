package main

import (
	"archive/tar"
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"math/rand"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"syscall"
)

type row struct {
	sum [32]byte
	n   uint32
}
type cutting struct {
	buf  []byte
	rows []row
}

func (c *cutting) emit(final bool) {
	for len(c.buf) == cdcMaxChunkSize || final && len(c.buf) > 0 {
		n := findCDCBoundary(c.buf)
		c.rows = append(c.rows, row{sha256.Sum256(c.buf[:n]), uint32(n)})
		copy(c.buf, c.buf[n:])
		c.buf = c.buf[:len(c.buf)-n]
	}
}
func (c *cutting) Write(p []byte) (int, error) {
	total := len(p)
	for len(p) > 0 {
		n := min(len(p), cdcMaxChunkSize-len(c.buf))
		c.buf = append(c.buf, p[:n]...)
		p = p[n:]
		c.emit(false)
	}
	return total, nil
}

type input struct {
	Path, Name, SHA string
	Size            int64
	Extra           bool
}
type corpus struct {
	Name  string
	Files []input
}

func must(e error) {
	if e != nil {
		panic(e)
	}
}
func collect(root string, cap int64) corpus {
	c := corpus{Name: filepath.Base(root)}
	var n int64
	must(filepath.WalkDir(root, func(p string, d fs.DirEntry, e error) error {
		if e != nil {
			return e
		}
		if d.IsDir() || !d.Type().IsRegular() || n >= cap {
			return nil
		}
		st, e := d.Info()
		if e != nil {
			return e
		}
		if st.Size() == 0 || st.Size() > 24<<20 {
			return nil
		}
		name, e := filepath.Rel(root, p)
		if e != nil {
			return e
		}
		if strings.Contains(name, "__pycache__") {
			return nil
		}
		f, e := os.Open(p)
		if e != nil {
			return e
		}
		defer f.Close()
		h := sha256.New()
		nn, e := io.Copy(h, f)
		if e != nil {
			return e
		}
		if nn != st.Size() {
			return fmt.Errorf("size changed")
		}
		c.Files = append(c.Files, input{p, name, fmt.Sprintf("%x", h.Sum(nil)), st.Size(), len(c.Files)%19 == 7})
		n += st.Size()
		return nil
	}))
	return c
}
func archive(c corpus, stage int) ([]row, int64, string) {
	cut := &cutting{buf: make([]byte, 0, cdcMaxChunkSize)}
	hash := sha256.New()
	tw := tar.NewWriter(io.MultiWriter(cut, hash))
	files := append([]input(nil), c.Files...)
	if stage == 2 {
		// A real member group moves earlier; member bytes remain identical.
		n := len(files) / 7
		files = append(append([]input(nil), files[n:2*n]...), append(files[:n:n], files[2*n:]...)...)
	}
	for _, f := range files {
		if stage == 0 && f.Extra {
			continue
		}
		h := &tar.Header{Name: f.Name, Mode: 0600, Size: f.Size, Typeflag: tar.TypeReg, Format: tar.FormatPAX}
		must(tw.WriteHeader(h))
		in, e := os.Open(f.Path)
		must(e)
		hh := sha256.New()
		n, e := io.Copy(io.MultiWriter(tw, hh), in)
		must(e)
		must(in.Close())
		if n != f.Size || fmt.Sprintf("%x", hh.Sum(nil)) != f.SHA {
			panic("source pin")
		}
	}
	must(tw.Close())
	cut.emit(true)
	var n int64
	for _, r := range cut.rows {
		n += int64(r.n)
	}
	return cut.rows, n, fmt.Sprintf("%x", hash.Sum(nil))
}

type leaf struct {
	sum         [32]byte
	rows, bytes int
	body        []byte
}
type mode struct {
	name         string
	lo, hi, mask int
}

func pack(rows []row, m mode) ([]leaf, []byte) {
	var ls []leaf
	start := 0
	for i, r := range rows {
		n := i - start + 1
		hit := m.mask != 0 && n >= m.lo && int(binary.LittleEndian.Uint16(r.sum[:]))&m.mask == 0
		if n < m.hi && !hit && i+1 != len(rows) {
			continue
		}
		b := binary.LittleEndian.AppendUint32([]byte("ZPTL"), uint32(n))
		nb := 0
		for _, x := range rows[start : i+1] {
			b = append(b, x.sum[:]...)
			b = binary.LittleEndian.AppendUint32(b, x.n)
			nb += int(x.n)
		}
		ls = append(ls, leaf{sha256.Sum256(b), n, nb, b})
		start = i + 1
	}
	// Same explicit count and byte-span index contract for every contender.
	index := binary.LittleEndian.AppendUint32([]byte("ZPTR"), uint32(len(rows)))
	for _, l := range ls {
		index = append(index, l.sum[:]...)
		index = binary.LittleEndian.AppendUint32(index, uint32(l.rows))
		index = binary.LittleEndian.AppendUint64(index, uint64(l.bytes))
	}
	return ls, index
}

// Reuse whole exact leaves from the preceding committed logical part only.
// Deterministic longest-match selection; gap framing uses equal indexed contract.
// This reference counts row comparisons and deliberately makes no bound claim
// for dense repeated first/last witnesses before a native implementation.
func priorPack(rows []row, previous []leaf) ([]leaf, []byte, int64) {
	if len(previous) == 0 {
		l, i := pack(rows, mode{"fixed1024", 1024, 1024, 0})
		return l, i, 0
	}
	byFirst := map[row][]leaf{}
	for _, l := range previous {
		r := row{[32]byte(l.body[8:40]), binary.LittleEndian.Uint32(l.body[40:44])}
		byFirst[r] = append(byFirst[r], l)
	}
	for k, v := range byFirst {
		sort.SliceStable(v, func(i, j int) bool { return v[i].rows > v[j].rows })
		byFirst[k] = v
	}
	var ls []leaf
	gap := 0
	var compared int64
	flush := func(end int) {
		if gap < end {
			l, _ := pack(rows[gap:end], mode{"gap", 256, 1024, 511})
			ls = append(ls, l...)
		}
	}
	for i := 0; i < len(rows); {
		var best *leaf
		for _, l := range byFirst[rows[i]] {
			if l.rows > len(rows)-i {
				continue
			}
			last := 8 + (l.rows-1)*36
			r := rows[i+l.rows-1]
			compared++
			if !bytes.Equal(l.body[last:last+32], r.sum[:]) || binary.LittleEndian.Uint32(l.body[last+32:]) != r.n {
				continue
			}
			match := true
			for j := 0; j < l.rows; j++ {
				at := 8 + j*36
				r := rows[i+j]
				compared++
				if !bytes.Equal(l.body[at:at+32], r.sum[:]) || binary.LittleEndian.Uint32(l.body[at+32:]) != r.n {
					match = false
					break
				}
			}
			if match {
				copy := l
				best = &copy
				break
			}
		}
		if best == nil {
			i++
			continue
		}
		flush(i)
		ls = append(ls, *best)
		i += best.rows
		gap = i
	}
	flush(len(rows))
	index := binary.LittleEndian.AppendUint32([]byte("ZPTR"), uint32(len(rows)))
	for _, l := range ls {
		index = append(index, l.sum[:]...)
		index = binary.LittleEndian.AppendUint32(index, uint32(l.rows))
		index = binary.LittleEndian.AppendUint64(index, uint64(l.bytes))
	}
	return ls, index, compared
}
func verify(rows []row, ls []leaf, idx []byte) {
	if len(idx) != 8+44*len(ls) || int(binary.LittleEndian.Uint32(idx[4:])) != len(rows) {
		panic("root")
	}
	n := 0
	for j, l := range ls {
		p := idx[8+j*44:]
		if sha256.Sum256(l.body) != l.sum || !bytes.Equal(l.sum[:], p[:32]) || int(binary.LittleEndian.Uint32(p[32:])) != l.rows || int(binary.LittleEndian.Uint64(p[36:])) != l.bytes {
			panic("index binding")
		}
		size := 0
		for at := 8; at < len(l.body); at += 36 {
			r := rows[n]
			if !bytes.Equal(l.body[at:at+32], r.sum[:]) || binary.LittleEndian.Uint32(l.body[at+32:]) != r.n {
				panic("row order")
			}
			size += int(r.n)
			n++
		}
		if size != l.bytes {
			panic("size")
		}
	}
	if n != len(rows) {
		panic("total")
	}
}
func allocated(path string) int64 {
	var st syscall.Stat_t
	must(syscall.Stat(path, &st))
	return st.Blocks * 512
}
func main() {
	modes := []mode{{"fixed1024", 1024, 1024, 0}, {"fixed768", 768, 768, 0}, {"cdc256-1024", 256, 1024, 511}, {"cdc512-1024", 512, 1024, 511}, {"prior-exact", 0, 0, 0}}
	roots := []string{"/usr/lib/python3/dist-packages", "/usr/bin", "/usr/include"}
	for _, r := range roots {
		c := collect(r, 192<<20)
		b, e := json.Marshal(c)
		must(e)
		must(os.WriteFile(c.Name+"-sources.json", b, 0600))
		stages := make([][]row, 3)
		sizes := make([]int64, 3)
		for k := range stages {
			var hash string
			stages[k], sizes[k], hash = archive(c, k)
			fmt.Printf("corpus=%s stage=%d files=%d logical=%d refs=%d tarSHA=%s\n", c.Name, k, len(c.Files), sizes[k], len(stages[k]), hash)
		}
		for _, m := range modes {
			dir, e := os.MkdirTemp("", "page2540-")
			must(e)
			unique := map[[32]byte]bool{}
			var alloc, logical int64
			publish := func(b []byte) (int64, int64) {
				sha := sha256.Sum256(b)
				if unique[sha] {
					return 0, 0
				}
				unique[sha] = true
				name := filepath.Join(dir, hex.EncodeToString(sha[:]))
				must(os.WriteFile(name, b, 0600))
				return int64(len(b)), allocated(name)
			}
			var previous []leaf
			for k, rows := range stages {
				var ls []leaf
				var idx []byte
				var compared int64
				if m.name == "prior-exact" {
					ls, idx, compared = priorPack(rows, previous)
					previous = ls
				} else {
					ls, idx = pack(rows, m)
				}
				verify(rows, ls, idx)
				var added, stageAlloc int64
				n, a := publish(idx)
				added += n
				stageAlloc += a
				for _, l := range ls {
					n, a = publish(l.body)
					added += n
					stageAlloc += a
				}
				logical += added
				alloc += stageAlloc
				// Exact selected reference rows by byte range, compare against linear original.
				rng := rand.New(rand.NewSource(2540))
				var demand, calls int64
				prefix := make([]int64, len(ls)+1)
				for i, l := range ls {
					prefix[i+1] = prefix[i] + int64(l.bytes)
				}
				offsets := make([]int64, len(rows)+1)
				for i, r := range rows {
					offsets[i+1] = offsets[i] + int64(r.n)
				}
				for j := 0; j < 192; j++ {
					off := rng.Int63n(sizes[k])
					window := []int64{4096, 1 << 20, 64 << 20}[j%3]
					end := min(sizes[k], off+window)
					first := sort.Search(len(ls), func(i int) bool { return prefix[i+1] > off })
					last := sort.Search(len(ls), func(i int) bool { return prefix[i] >= end })
					demand += int64(len(idx))
					calls++
					var chosen []row
					var at int64
					at = prefix[first]
					for _, l := range ls[first:last] {
						demand += int64(len(l.body))
						calls++
						for p := 8; p < len(l.body); p += 36 {
							n := binary.LittleEndian.Uint32(l.body[p+32:])
							z := at + int64(n)
							if z > off && at < end {
								chosen = append(chosen, row{[32]byte(l.body[p : p+32]), n})
							}
							at = z
						}
					}
					i0 := sort.Search(len(rows), func(i int) bool { return offsets[i+1] > off })
					i1 := sort.Search(len(rows), func(i int) bool { return offsets[i] >= end })
					if len(chosen) != i1-i0 {
						panic("selection size")
					}
					for i, r := range chosen {
						if r != rows[i0+i] {
							panic("selection mismatch")
						}
					}
				}
				fmt.Printf("mode=%s corpus=%s stage=%d leaves=%d root=%d new=%d new_alloc=%d cumulative=%d cumulative_alloc=%d selection192=%d calls=%d comparisons=%d\n", m.name, c.Name, k, len(ls), len(idx), added, stageAlloc, logical, alloc, demand, calls, compared)
			}
			must(os.RemoveAll(dir))
		}
	}
}
