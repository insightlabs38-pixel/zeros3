package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"hash/crc32"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
)

func ma178LegacyOracle(t *testing.T, d snapshotDescriptorV1) []byte {
	t.Helper()
	p, e := json.Marshal(d)
	if e != nil {
		t.Fatal(e)
	}
	f := make([]byte, 10)
	copy(f, snapshotMagic)
	binary.BigEndian.PutUint16(f[4:], snapshotFormatVersion)
	binary.BigEndian.PutUint32(f[6:], uint32(len(p)))
	f = append(f, p...)
	var suffix [4]byte
	binary.BigEndian.PutUint32(suffix[:], crc32.Checksum(f, castagnoliTable))
	return append(f, suffix[:]...)
}
func TestMA178PortableGoldenAndFallback(t *testing.T) {
	root := t.TempDir()
	s, e := OpenStore(root)
	if e != nil {
		t.Fatal(e)
	}
	defer func() {
		if s != nil {
			s.Close()
		}
	}()
	d := ma178Descriptor(9)
	d.Entries[0].Key = "a<&>\u2028\""
	d.Entries[0].ContentType = "text/<&>"
	d.Entries[0].ETag = "x\t⛄"
	check := func(d snapshotDescriptorV1, wantPaged bool) {
		t.Helper()
		want := ma178LegacyOracle(t, d)
		flat, e := encodeSnapshotDescriptor(d)
		if e != nil || !bytes.Equal(flat, want) {
			t.Fatal("flat bytes changed", e)
		}
		if e = s.publishSnapshot(d); e != nil {
			t.Fatal(e)
		}
		raw, e := os.ReadFile(s.snapshotPath(d.SnapshotID))
		if e != nil {
			t.Fatal(e)
		}
		if paged := bytes.HasPrefix(raw, []byte(snapshotPagesMagic)); paged != wantPaged {
			t.Fatal("unexpected format", paged)
		}
		_, portable, e := s.decodeStoredSnapshot(raw, nil)
		if e != nil || !bytes.Equal(portable, want) {
			t.Fatal("portable bytes changed", e)
		}
		if wantPaged {
			i, e := decodeSnapshotPageIndex(raw)
			if e != nil || sha256.Sum256(want) != i.legacy {
				t.Fatal("portable SHA changed", e)
			}
		}
	}
	check(d, false)
	if e = s.enableSnapshotPages(); e != nil {
		t.Fatal(e)
	}
	d.SnapshotID = newUUIDv7()
	check(d, true)
	check(d, true)
	d.SnapshotID = newUUIDv7()
	d.Entries = nil
	check(d, true)
	d.SnapshotID = newUUIDv7()
	d.Entries = []snapshotEntryV1{}
	check(d, true)
	d = ma178Descriptor(1)
	d.SnapshotID = newUUIDv7()
	d.Entries[0].Key = strings.Repeat("a", metaPageKeyMax+1)
	check(d, false)
	if e = s.Close(); e != nil {
		t.Fatal(e)
	}
	s, e = OpenStore(root)
	if e != nil {
		t.Fatal(e)
	}
	if _, e = s.listSnapshotSummaries176(); e != nil {
		t.Fatal(e)
	}
}
func TestMA178ConcurrentPublishAndComparisonFailure(t *testing.T) {
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	if e = s.enableSnapshotPages(); e != nil {
		t.Fatal(e)
	}
	d := ma178Descriptor(759)
	var wg sync.WaitGroup
	ids := make([]string, 6)
	ee := make([]error, len(ids))
	for i := range ids {
		ids[i] = newUUIDv7()
		local := d
		local.SnapshotID = ids[i]
		wg.Go(func() { ee[i] = s.publishSnapshot(local) })
	}
	wg.Wait()
	var root [32]byte
	for i, err := range ee {
		if err != nil {
			t.Fatal(i, err)
		}
		raw, err := os.ReadFile(s.snapshotPath(ids[i]))
		if err != nil {
			t.Fatal(err)
		}
		idx, err := decodeSnapshotPageIndex(raw)
		if err != nil {
			t.Fatal(err)
		}
		if i == 0 {
			root = idx.root
		} else if root != idx.root {
			t.Fatal("same rows produced differing page roots")
		}
		if _, _, err = s.decodeStoredSnapshot(raw, nil); err != nil {
			t.Fatal(err)
		}
	}
	path := filepath.Join(s.root, snapshotPagesDir, hex.EncodeToString(root[:]))
	if e = os.WriteFile(path, []byte("damaged test page"), 0600); e != nil {
		t.Fatal(e)
	}
	d.SnapshotID = newUUIDv7()
	if e = s.publishSnapshot(d); !errors.Is(e, errSnapshotCorrupt) {
		t.Fatal("damaged existing page accepted", e)
	}
	if _, e = os.Stat(s.snapshotPath(d.SnapshotID)); !os.IsNotExist(e) {
		t.Fatal("index published on failed page proof", e)
	}
}
