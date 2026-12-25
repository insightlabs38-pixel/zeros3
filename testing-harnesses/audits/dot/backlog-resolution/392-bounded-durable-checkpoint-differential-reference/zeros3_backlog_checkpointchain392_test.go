package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"
)

// Independent archive reference. The native journal and original generation
// are authoritative. Every archived record has its own content digest, exact
// previous record, native whole-generation digest, and original native tail.
type cc392Record struct {
	prev, native [32]byte
	delta, tail  []byte
}

func cc392Encode(r cc392Record) []byte {
	b := append([]byte("ZCKREF01"), r.prev[:]...)
	b = append(b, r.native[:]...)
	b = binary.LittleEndian.AppendUint32(b, uint32(len(r.delta)))
	b = append(b, r.delta...)
	b = append(b, r.tail...)
	return b
}
func cc392Read(dir string, id [32]byte) (cc392Record, error) {
	var r cc392Record
	b, e := os.ReadFile(filepath.Join(dir, hex.EncodeToString(id[:])))
	if e != nil {
		return r, e
	}
	if sha256.Sum256(b) != id || len(b) < 76 || string(b[:8]) != "ZCKREF01" {
		return r, errors.New("checkpoint reference digest")
	}
	r.prev = [32]byte(b[8:40])
	r.native = [32]byte(b[40:72])
	n := uint64(binary.LittleEndian.Uint32(b[72:76]))
	if n > uint64(len(b)-76) {
		return r, errors.New("reference framing")
	}
	r.delta, r.tail = b[76:76+n], b[76+n:]
	return r, nil
}
func cc392SyncFile(dir, name string, p []byte) error {
	f, e := os.CreateTemp(dir, ".staged-")
	if e != nil {
		return e
	}
	defer os.Remove(f.Name())
	if _, e = f.Write(p); e != nil {
		f.Close()
		return e
	}
	if e = f.Sync(); e != nil {
		f.Close()
		return e
	}
	if e = f.Close(); e != nil {
		return e
	}
	if e = os.Rename(f.Name(), filepath.Join(dir, name)); e != nil {
		return e
	}
	return syncDir(dir)
}
func cc392Stage(dir string, r cc392Record) ([32]byte, int, error) {
	b := cc392Encode(r)
	id := sha256.Sum256(b)
	return id, len(b), cc392SyncFile(dir, hex.EncodeToString(id[:]), b)
}
func cc392Head(dir string) ([32]byte, error) {
	b, e := os.ReadFile(filepath.Join(dir, "HEAD"))
	if e != nil {
		return [32]byte{}, e
	}
	if len(b) != 64 || sha256.Sum256(b[:32]) != [32]byte(b[32:]) {
		return [32]byte{}, errors.New("reference head identity")
	}
	return [32]byte(b[:32]), nil
}
func cc392Publish(dir string, id [32]byte) error {
	c := sha256.Sum256(id[:])
	return cc392SyncFile(dir, "HEAD", append(bytes.Clone(id[:]), c[:]...))
}
func cc392Replay(t *testing.T, dir string, id [32]byte, max int) ([]byte, int, error) {
	t.Helper()
	var rev []cc392Record
	for id != ([32]byte{}) {
		if len(rev) == max {
			return nil, len(rev), errors.New("reference chain budget")
		}
		r, e := cc392Read(dir, id)
		if e != nil {
			return nil, len(rev), e
		}
		rev = append(rev, r)
		id = r.prev
	}
	var state cd390Rows
	var raw []byte
	for i := len(rev) - 1; i >= 0; i-- {
		r := rev[i]
		cd390Apply(t, &state, cd390Unzip(t, r.delta))
		raw = cd390Rebuild(t, state, cd390Unzip(t, r.tail))
		if sha256.Sum256(raw) != r.native {
			return nil, len(rev), errors.New("native generation digest")
		}
	}
	return raw, len(rev), nil
}

func TestBacklogCheckpointChain392(t *testing.T) {
	storeDir := t.TempDir()
	dir := t.TempDir()
	s, e := OpenStore(storeDir)
	if e != nil {
		t.Fatal(e)
	}
	defer func() { s.Close() }()
	s.mu.Lock()
	s.ns.auto = false
	s.mu.Unlock()
	if e = s.CreateBucket("b"); e != nil {
		t.Fatal(e)
	}
	const keys = 4096
	wants := map[string][]byte{}
	put := func(k string, b []byte) {
		if e := cd390Put(s, k, b); e != nil {
			t.Fatal(e)
		}
		wants[k] = b
	}
	for i := range keys {
		put(fmt.Sprintf("item/%06d", i*2), []byte(fmt.Sprintf("ref body %d", i%23)))
	}
	var prev cd390Rows
	var head [32]byte
	var gens []cd390Gen
	var heads [][32]byte
	var total, full int
	for epoch := 0; epoch <= 8; epoch++ {
		if epoch > 0 {
			for i := 0; i < 41; i++ {
				k := (i*97 + epoch*17) % keys
				put(fmt.Sprintf("item/%06d", k*2), []byte(fmt.Sprintf("update %d/%d", epoch, i)))
			}
			if epoch >= 5 {
				for i := 0; i < 41; i++ {
					k := (i*113 + epoch*11) % keys
					put(fmt.Sprintf("item/%06d", k*2+1), []byte("insert"))
				}
			}
		}
		g := cd390Capture(t, s)
		gens = append(gens, g)
		base := epoch%4 == 0
		pred, previous := head, prev
		if base {
			pred = [32]byte{}
			previous = cd390Rows{}
		}
		r := cc392Record{prev: pred, native: sha256.Sum256(g.raw), delta: cd390Zip(t, cd390Delta(previous, g.rows)), tail: cd390Zip(t, g.tail)}
		before := time.Now()
		id, n, e := cc392Stage(dir, r)
		if e != nil {
			t.Fatal(e)
		}
		stageTime := time.Since(before)
		if epoch > 0 {
			// Interrupt before head publication: new record is durable but previous
			// committed reference remains exactly reconstructible.
			old, e := cc392Head(dir)
			if e != nil || old != head {
				t.Fatal("prior head", e)
			}
			got, _, e := cc392Replay(t, dir, old, 4)
			if e != nil || !bytes.Equal(got, gens[epoch-1].raw) {
				t.Fatal("prepublish recovery", epoch, e)
			}
		}
		if e = cc392Publish(dir, id); e != nil {
			t.Fatal(e)
		}
		h, e := cc392Head(dir)
		if e != nil || h != id {
			t.Fatal("committed head", e)
		}
		at := time.Now()
		got, depth, e := cc392Replay(t, dir, h, 4)
		wall := time.Since(at)
		if e != nil || !bytes.Equal(got, g.raw) {
			t.Fatal("exact bounded recovery", epoch, e)
		}
		total += n
		full += len(cd390Zip(t, g.raw)) + 8
		t.Logf("epoch=%d base=%t current=%d history=%d native=%d actual_record=%d chain_depth=%d durable_stage=%v exact_recovery=%v total_record_bytes=%d full_zip=%d", epoch, base, len(g.rows[0]), len(g.rows[1]), len(g.raw), n, depth, stageTime, wall, total, full)
		head, prev = id, g.rows
		heads = append(heads, id)
	}
	// The reconstructed generations are installed only in this owned scratch
	// store and read by the unchanged native checkpoint/journal path. Restoring
	// an older exact checkpoint must retain every subsequently acknowledged root.
	if e = s.Close(); e != nil {
		t.Fatal(e)
	}
	for _, i := range []int{0, 3, 5, 8} {
		raw, _, e := cc392Replay(t, dir, heads[i], 4)
		if e != nil {
			t.Fatal(e)
		}
		if e = cc392SyncFile(filepath.Join(storeDir, "journal"), nsGenName, raw); e != nil {
			t.Fatal(e)
		}
		f, e := os.Open(filepath.Join(storeDir, "journal", nsGenName))
		if e != nil {
			t.Fatal(e)
		}
		st, e := f.Stat()
		if e != nil {
			t.Fatal(e)
		}
		meta, _, e := readNSGenTrailer(f, st.Size()-32)
		f.Close()
		if e != nil {
			t.Fatal(e)
		}
		s, e = OpenStore(storeDir)
		if e != nil {
			t.Fatal(e)
		}
		// Verify actual native adoption rather than only a rebuild fallback.
		if s.ns.gen == nil || s.ns.gen.meta.Sequence != meta.Sequence {
			t.Fatal("native checkpoint was not adopted", i, meta.Sequence)
		}
		for k, w := range wants {
			ent, m, e := s.headServed("b", k)
			if e != nil {
				t.Fatal(k, e)
			}
			b, e := s.readServedRange(m, 0, int64(len(w)))
			if e != nil || ent.size != int64(len(w)) || !bytes.Equal(b, w) {
				t.Fatal(k, "suffix recovery", e)
			}
		}
		vr, e := s.Verify(true)
		if e != nil || !vr.OK() {
			t.Fatal(e, vr.Issues)
		}
		t.Logf("native_adopted_epoch=%d exact_checkpoint_sequence=%d all_current_roots=%d deep=true", i, meta.Sequence, len(wants))
		if e = s.Close(); e != nil {
			t.Fatal(e)
		}
	}
}
