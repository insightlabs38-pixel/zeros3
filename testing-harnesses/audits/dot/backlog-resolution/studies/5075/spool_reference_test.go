package main

import (
	"bufio"
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
)

func (s *Store) recordsImportSpool5075(src io.Reader, asNew bool, o *owner, threshold int64, observe func(*recImport5075)) (*RecordsImportResult, error) {
	if s.sharedOpen {
		return nil, errors.New("records: the store is open read-only")
	}
	x := &recExportReader{r: bufio.NewReaderSize(src, 1<<16), h: sha256.New()}
	bad := func(why string) error { return fmt.Errorf("%w: export file: %s", errRecords, why) }
	if b, err := x.read(len(recExportMagic)); err != nil || string(b) != recExportMagic {
		return nil, bad("not an export of records")
	}
	line, err := x.line(1 << 20)
	if err != nil {
		return nil, bad("header")
	}
	var head RecordsExportHead
	if json.Unmarshal(line, &head) != nil || head.Version != recAPIVersion || !validSnapshotUUID(head.ID) || len(head.Generations) == 0 ||
		head.Base != 0 && !isHexDigest(head.BaseCommit) {
		return nil, bad("header")
	}
	if asNew && head.Base != 0 {
		return nil, bad("a file with a base continues its collection; it cannot make a new one")
	}
	in := &recImport5075{head: &head, held: &held5075{dir: filepath.Join(s.root, "tmp"), threshold: threshold, mem: map[[32]byte][]byte{}}, owner: o}
	defer in.held.close()
	if o != nil && head.Base != 0 {
		return nil, fmt.Errorf("%w: below an owner's prefix an import file holds all its generations name: export it with base 0", errRecords)
	}
	for {
		mark, err := x.read(8)
		if err != nil {
			return nil, bad("truncated")
		}
		if string(mark) == recExportEnd {
			break
		}
		rest, err := x.read(29)
		if err != nil {
			return nil, bad("truncated")
		}
		eh := append(slices.Clone(mark), rest...)
		kind, size := eh[0], binary.LittleEndian.Uint32(eh[1:5])
		sum := [32]byte(eh[5:37])
		if kind < recExNode || kind > recExRoot || size == 0 || size > cdcMaxChunkSize {
			return nil, bad("entry")
		}
		if in.bytes += int64(size); in.bytes > 4*recBatchBytes {
			return nil, bad("larger than one import holds")
		}
		b, err := x.read(int(size))
		if err != nil {
			return nil, bad("truncated")
		}
		if sha256.Sum256(b) != sum {
			return nil, bad(fmt.Sprintf("entry %x is not what its digest says", sum))
		}
		switch kind {
		case recExRoot:
			r, err := parseRecordsRoot(b)
			if err != nil {
				return nil, err
			}
			if n := len(in.roots); r.ID != head.ID || n == len(head.Generations) || r.Gen != head.Generations[n] || n > 0 && r.Gen <= in.roots[n-1].Gen {
				return nil, bad("roots out of order")
			}
			in.roots = append(in.roots, r)
		case recExNode:
			if len(b) < 5 {
				return nil, bad("node")
			}
			if _, err := recMap.parse(b, b[4]); err != nil {
				return nil, err
			}
			if err := in.held.put(sum, b); err != nil {
				return nil, err
			}
			in.nodes = append(in.nodes, sum)
		default:
			if err := in.held.put(sum, b); err != nil {
				return nil, err
			}
			in.chunks = append(in.chunks, sum)
		}
	}
	whole := x.h.Sum(nil)
	trailer, err := x.read(32)
	if err != nil {
		return nil, bad("truncated")
	}
	if !bytes.Equal(trailer, whole) {
		return nil, bad("its digest does not match")
	}
	if len(in.roots) != len(head.Generations) {
		return nil, bad("roots missing")
	}
	in.res = &RecordsImportResult{ID: head.ID, Bytes: x.n}
	if observe != nil {
		observe(in)
	}
	return in.res, s.recImportChecked5075(in, asNew)
}

type recImport5075 struct {
	head          *RecordsExportHead
	roots         []*RecordsRoot
	held          *held5075
	nodes, chunks [][32]byte
	bytes         int64
	res           *RecordsImportResult
	owner         *owner // below its prefix (DF239)
}

// recImportChecked checks the roots' lineage and that every node and chunk they name is in the file or the store, stores
// what the store lacks, and publishes the roots in order.
func (s *Store) recImportChecked5075(in *recImport5075, asNew bool) error {
	head := in.head
	id := head.ID
	if asNew {
		id = newUUIDv7()
	}
	defer s.recLock(id)()
	defer s.beginOp()()
	have, err := s.RecordsGenerations(id)
	if err != nil && !errors.Is(err, errNoSuchRecords) {
		return err
	}
	if o := in.owner; o != nil && len(have) > 0 {
		if err := s.ownHas(o, "records", id, errNoSuchRecords); err != nil {
			return err
		}
	}
	var at *RecordsRoot // the store's head, which the file must continue
	if len(have) > 0 {
		if at, err = s.RecordsRootAt(id, have[len(have)-1]); err != nil {
			return err
		}
	}
	// What the store holds of the file's generations must be the same; the rest must follow the store's head.
	start := 0
	for start < len(in.roots) && slices.Contains(have, in.roots[start].Gen) && !asNew {
		r, err := s.RecordsRootAt(id, in.roots[start].Gen)
		if err != nil {
			return err
		}
		if r.commit != in.roots[start].commit {
			return fmt.Errorf("%w: the store holds a different generation %s", errRecordsConflict, volKey(id, r.Gen))
		}
		start++
	}
	in.res.Present = start
	todo := in.roots[start:]
	prev := (*RecordsRoot)(nil)
	if start > 0 {
		prev = in.roots[start-1]
	}
	if len(todo) > 0 && !asNew {
		switch {
		case at == nil && head.Base != 0:
			return fmt.Errorf("%w: the file builds on generation %d, which the store does not hold", errNoSuchRecords, head.Base)
		case at != nil && (prev == nil && (head.Base == 0 || at.Gen != head.Base || hex.EncodeToString(at.commit[:]) != head.BaseCommit) ||
			prev != nil && at.commit != prev.commit):
			return fmt.Errorf("%w: the store's head %d is not the generation the file continues", errRecordsConflict, at.Gen)
		}
	}
	// Lineage: each root names its parent, the one before it in the file, or the base.
	parentOf := map[uint64][32]byte{}
	if at != nil {
		parentOf[at.Gen] = at.commit
	}
	for _, r := range in.roots {
		if r.ParentGen != 0 {
			if p, ok := parentOf[r.ParentGen]; ok && p != r.Parent {
				return fmt.Errorf("%w: generation %d names another parent", errRecordsRoot, r.Gen)
			}
		}
		parentOf[r.Gen] = r.commit
	}
	// Everything the new roots name is in the file or in the store.
	ok := map[[32]byte]bool{}
	var walk func(ref volRef) error
	walk = func(ref volRef) error {
		if ref.n == 0 || ok[ref.sum] {
			return nil
		}
		ok[ref.sum] = true
		b, inFile, err := in.held.get(ref.sum)
		if err != nil {
			return err
		}
		if !inFile && in.owner != nil {
			return fmt.Errorf("%w: node %x is not in the file, which below an owner's prefix holds all it names", errRecords, ref.sum)
		}
		if !inFile {
			s.mpin(ref.sum) // before the presence check (section 13d2)
			if _, err := s.casStatPut(ref.sum); err != nil {
				return fmt.Errorf("%w: node %x is neither in the file nor in the store", errRecords, ref.sum)
			}
			return nil // the store's own map below it is whole (verify says otherwise)
		}
		if int(ref.n) != len(b) {
			return fmt.Errorf("%w: node %x has another length", errRecords, ref.sum)
		}
		n, err := recMap.parse(b, ref.level)
		if err != nil {
			return err
		}
		for _, k := range n.kids {
			if err := walk(k); err != nil {
				return err
			}
		}
		for _, raw := range n.vals {
			if len(raw) == 0 || raw[0] != recFormChunked {
				continue
			}
			v, err := recDecode(raw)
			if err != nil {
				return err
			}
			for _, c := range v.chunks {
				if ok[c.sum] {
					continue
				}
				ok[c.sum] = true
				if cb, inFile := in.held.size(c.sum); inFile {
					if int64(cb) != c.n {
						return fmt.Errorf("%w: chunk %x has another length", errRecords, c.sum)
					}
					continue
				}
				if in.owner != nil {
					return fmt.Errorf("%w: chunk %x is not in the file, which below an owner's prefix holds all it names", errRecords, c.sum)
				}
				s.mpin(c.sum)
				if n, err := s.casStatPut(c.sum); err != nil || n != c.n {
					return fmt.Errorf("%w: chunk %x is neither in the file nor in the store", errRecords, c.sum)
				}
			}
		}
		return nil
	}
	for _, r := range todo {
		if err := walk(r.tree); err != nil {
			return err
		}
	}
	if o := in.owner; o != nil && len(have) == 0 && len(todo) > 0 { // the row first, as for any new root of an owner
		if err := s.ownClaims([]ownClaim{{o, ownKey{"records", id}}}); err != nil {
			return err
		}
	}
	st := VolumeCommitStats{}
	k := s.newVolSink(in.bytes, &st)
	defer k.abort()
	for _, sum := range in.chunks {
		if ok[sum] {
			b, ok, e := in.held.get(sum)
			if e != nil {
				return e
			}
			if !ok {
				return errRecords
			}
			if err := k.put(sum, b, false); err != nil {
				return err
			}
		}
	}
	for _, sum := range in.nodes {
		if ok[sum] {
			b, ok, e := in.held.get(sum)
			if e != nil {
				return e
			}
			if !ok {
				return errRecords
			}
			if err := k.put(sum, b, true); err != nil {
				return err
			}
		}
	}
	if err := k.flush(); err != nil {
		return err
	}
	in.res.NodesNew, in.res.ChunksNew = st.NodesNew, st.BlocksNew
	renumber := map[uint64][32]byte{}
	for i, r := range todo {
		if asNew {
			n := &RecordsRoot{ID: id, Gen: uint64(i + 1), Created: r.Created, OriginID: r.ID, OriginGen: r.Gen, Origin: r.commit,
				Records: r.Records, KeyBytes: r.KeyBytes, ValueBytes: r.ValueBytes, Note: r.Note, tree: r.tree}
			if i > 0 {
				n.ParentGen, n.Parent = uint64(i), renumber[uint64(i)]
			}
			r = n
		}
		if err := s.recPublish(r); err != nil {
			return err
		}
		renumber[r.Gen] = r.commit
		in.res.Generations = append(in.res.Generations, r.Gen)
		in.res.Head = r
	}
	in.res.ID = id
	if in.res.Head == nil {
		in.res.Head = in.roots[len(in.roots)-1]
	}
	return nil
}

type spoolRef5075 struct {
	off int64
	n   int
}
type held5075 struct {
	dir                             string
	threshold, memBytes, spoolBytes int64
	mem                             map[[32]byte][]byte
	f                               *os.File
	ix                              map[[32]byte]spoolRef5075
}

func (h *held5075) close() {
	if h.f != nil {
		p := h.f.Name()
		h.f.Close()
		os.Remove(p)
	}
}
func (h *held5075) append(sum [32]byte, b []byte) error {
	if _, ok := h.ix[sum]; ok {
		return nil
	}
	n, e := h.f.WriteAt(b, h.spoolBytes)
	if e != nil {
		return e
	}
	if n != len(b) {
		return io.ErrShortWrite
	}
	h.ix[sum] = spoolRef5075{h.spoolBytes, n}
	h.spoolBytes += int64(n)
	return nil
}
func (h *held5075) put(sum [32]byte, b []byte) error {
	if h.f != nil {
		return h.append(sum, b)
	}
	if _, ok := h.mem[sum]; ok {
		return nil
	}
	if h.threshold > 0 && int64(len(b)) > h.threshold-h.memBytes {
		f, e := os.CreateTemp(h.dir, "rec-import-ref-*.tmp")
		if e != nil {
			return e
		}
		h.f = f
		h.ix = make(map[[32]byte]spoolRef5075, len(h.mem)+1)
		for k, v := range h.mem {
			if e := h.append(k, v); e != nil {
				return e
			}
		}
		h.mem = nil
		h.memBytes = 0
		return h.append(sum, b)
	}
	h.mem[sum] = b
	h.memBytes += int64(len(b))
	return nil
}
func (h *held5075) size(sum [32]byte) (int, bool) {
	if h.f == nil {
		b, ok := h.mem[sum]
		return len(b), ok
	}
	r, ok := h.ix[sum]
	return r.n, ok
}
func (h *held5075) get(sum [32]byte) ([]byte, bool, error) {
	if h.f == nil {
		b, ok := h.mem[sum]
		return b, ok, nil
	}
	r, ok := h.ix[sum]
	if !ok {
		return nil, false, nil
	}
	b := make([]byte, r.n)
	if _, e := h.f.ReadAt(b, r.off); e != nil {
		return nil, false, e
	}
	if sha256.Sum256(b) != sum {
		return nil, false, fmt.Errorf("private spool identity mismatch")
	}
	return b, true, nil
}
