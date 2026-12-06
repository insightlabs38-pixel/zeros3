package main

import (
	"bytes"
	"container/list"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strconv"
	"syscall"
	"testing"
)

type ma180PageSpot struct {
	segment int
	lr117Pos
}
type ma180Segment struct {
	ID       int
	IndexSHA [32]byte
}
type ma180Placement struct {
	root  string
	segs  []ma180Segment
	pages map[[32]byte]ma180PageSpot
}

func ma180Paths(root string, i int) lr117Pack {
	name := filepath.Join(root, "segment-"+strconv.Itoa(i))
	return lr117Pack{dir: root, path: name + ".data", idx: name + ".index"}
}
func ma180WriteSegment(s *Store, dst string, id, limit int, keys [][32]byte) (ma180Segment, error) {
	p := ma180Paths(dst, id)
	data := make([]byte, 0, 64<<10)
	pos := make(map[[32]byte]lr117Pos, len(keys))
	for _, k := range keys {
		fp := filepath.Join(s.root, snapshotPagesDir, hex.EncodeToString(k[:]))
		b, e := readBoundedFile(fp, metaPageLimit)
		if e != nil {
			return ma180Segment{}, e
		}
		if len(b) == 0 || len(b) > metaPageLimit || sha256.Sum256(b) != k {
			return ma180Segment{}, errSnapshotCorrupt
		}
		if _, duplicate := pos[k]; duplicate || len(b) > limit-len(data) {
			return ma180Segment{}, errors.New("duplicate or oversize segment")
		}
		pos[k] = lr117Pos{uint64(len(data)), uint32(len(b))}
		data = append(data, b...)
	}
	if e := writeFileDurable(filepath.Join(s.root, "tmp"), p.path, data); e != nil {
		return ma180Segment{}, e
	}
	ix := append([]byte("L117IDX1"), make([]byte, 8)...)
	binary.BigEndian.PutUint64(ix[8:16], uint64(len(pos)))
	keys = slices.Clone(keys)
	sort.Slice(keys, func(i, j int) bool { return bytes.Compare(keys[i][:], keys[j][:]) < 0 })
	for _, k := range keys {
		q := pos[k]
		ix = append(ix, k[:]...)
		ix = binary.BigEndian.AppendUint64(ix, q.offset)
		ix = binary.BigEndian.AppendUint32(ix, q.n)
	}
	h := sha256.Sum256(ix)
	ix = append(ix, h[:]...)
	if e := writeFileDurable(filepath.Join(s.root, "tmp"), p.idx, ix); e != nil {
		return ma180Segment{}, e
	}
	return ma180Segment{id, sha256.Sum256(ix)}, nil
}
func ma180SaveManifest(s *Store, dir string, parts []ma180Segment) error {
	data, e := json.Marshal(parts)
	if e != nil {
		return e
	}
	h := sha256.Sum256(data)
	data = append(data, h[:]...)
	if e = syncDir(dir); e != nil {
		return e
	}
	if e = writeFileDurable(filepath.Join(s.root, "tmp"), filepath.Join(dir, "manifest"), data); e != nil {
		return e
	}
	if e = syncDir(dir); e != nil {
		return e
	}
	return syncDir(filepath.Dir(dir))
}
func ma180Open(root string) (ma180Placement, error) {
	p := ma180Placement{root: root, pages: map[[32]byte]ma180PageSpot{}}
	data, e := readBoundedFile(filepath.Join(root, "manifest"), 1<<20)
	if e != nil {
		return p, e
	}
	if len(data) < 32 || len(data) > 1<<20 {
		return p, errors.New("bad capsule manifest length")
	}
	body := data[:len(data)-32]
	h := sha256.Sum256(body)
	if !bytes.Equal(h[:], data[len(data)-32:]) {
		return p, errors.New("bad capsule manifest digest")
	}
	if e = json.Unmarshal(body, &p.segs); e != nil {
		return p, e
	}
	prior := -1
	for _, seg := range p.segs {
		if seg.ID <= prior {
			return p, errors.New("segments not strictly ordered")
		}
		prior = seg.ID
		fp := ma180Paths(root, seg.ID)
		ix, e := readBoundedFile(fp.idx, 32<<20)
		if e != nil {
			return p, e
		}
		if sha256.Sum256(ix) != seg.IndexSHA {
			return p, errors.New("wrong segment index identity")
		}
		pos, e := ma180ParseCheckedIndex(fp, ix)
		if e != nil {
			return p, e
		}
		for k, q := range pos {
			if _, exists := p.pages[k]; exists {
				return p, errors.New("duplicate page in capsule")
			}
			p.pages[k] = ma180PageSpot{seg.ID, q}
		}
	}
	return p, nil
}

type ma180Handle struct {
	id int
	f  *os.File
}
type ma180Reader struct {
	p                             ma180Placement
	recency                       list.List
	hot                           map[int]*list.Element
	buffer                        []byte
	opens, peak, reads, readBytes int
}

func (r *ma180Reader) close() {
	for e := r.recency.Front(); e != nil; e = e.Next() {
		e.Value.(ma180Handle).f.Close()
	}
	r.recency.Init()
	r.hot = nil
}
func (r *ma180Reader) fetch(key [32]byte, reuse bool) ([]byte, error) {
	q, ok := r.p.pages[key]
	if !ok {
		return nil, os.ErrNotExist
	}
	if r.hot == nil {
		r.hot = map[int]*list.Element{}
	}
	e := r.hot[q.segment]
	if e == nil {
		if len(r.hot) == 8 {
			tail := r.recency.Back()
			h := tail.Value.(ma180Handle)
			h.f.Close()
			delete(r.hot, h.id)
			r.recency.Remove(tail)
		}
		f, err := os.Open(ma180Paths(r.p.root, q.segment).path)
		if err != nil {
			return nil, err
		}
		e = r.recency.PushFront(ma180Handle{q.segment, f})
		r.hot[q.segment] = e
		r.opens++
		r.peak = max(r.peak, len(r.hot))
	} else {
		r.recency.MoveToFront(e)
	}
	var b []byte
	if reuse {
		if cap(r.buffer) < int(q.n) {
			r.buffer = make([]byte, q.n)
		}
		b = r.buffer[:q.n]
	} else {
		b = make([]byte, q.n)
	}
	n, err := e.Value.(ma180Handle).f.ReadAt(b, int64(q.offset))
	r.reads++
	r.readBytes += n
	return b, err
}
func ma180Blocks(t *testing.T, starting string) int64 {
	t.Helper()
	var total int64
	e := filepath.WalkDir(starting, func(path string, d os.DirEntry, e error) error {
		if e != nil {
			return e
		}
		var st syscall.Stat_t
		if e = syscall.Stat(path, &st); e != nil {
			return e
		}
		total += st.Blocks * 512
		return nil
	})
	if e != nil {
		t.Fatal(e)
	}
	return total
}
func ma180ErrorLabel(p ma180Placement) string {
	return fmt.Sprint(len(p.segs), " segments ", len(p.pages), " pages")
}
