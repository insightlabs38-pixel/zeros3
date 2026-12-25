package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"syscall"
	"testing"
	"time"
)

type sp308extent struct {
	off  int64
	data []byte
}

func sp308Wire(path string, size int64, digest [32]byte, forceDense bool) ([]byte, int64, error) {
	in, e := os.Open(path)
	if e != nil {
		return nil, 0, e
	}
	defer in.Close()
	var spans []sp308extent
	var payload int64
	for off := int64(0); off < size; {
		data, hole := off, size
		if !forceDense {
			d, e := in.Seek(off, seekData)
			if errors.Is(e, syscall.ENXIO) {
				break
			}
			if e == nil {
				data = min(d, size)
				if data == size {
					break
				}
				h, e := in.Seek(data, seekHole)
				if e == nil {
					hole = min(h, size)
				}
			}
		}
		if data < off || hole <= data {
			return nil, 0, fmt.Errorf("invalid extent geometry")
		}
		b := make([]byte, hole-data)
		if _, e = io.ReadFull(io.NewSectionReader(in, data, hole-data), b); e != nil {
			return nil, 0, e
		}
		spans = append(spans, sp308extent{data, b})
		payload += hole - data
		off = hole
	}
	b := []byte("ZS308")
	b = binary.AppendUvarint(b, uint64(size))
	b = append(b, digest[:]...)
	b = binary.AppendUvarint(b, uint64(len(spans)))
	for _, s := range spans {
		b = binary.AppendUvarint(b, uint64(s.off))
		b = binary.AppendUvarint(b, uint64(len(s.data)))
		b = append(b, s.data...)
	}
	return b, payload, nil
}
func sp308Restore(path string, b []byte, expected [32]byte, size int64) error {
	if len(b) < 5 || string(b[:5]) != "ZS308" {
		return fmt.Errorf("reference header")
	}
	b = b[5:]
	u := func() (uint64, bool) {
		n, k := binary.Uvarint(b)
		if k <= 0 {
			return 0, false
		}
		b = b[k:]
		return n, true
	}
	n, ok := u()
	if !ok || n != uint64(size) || len(b) < 32 || !bytes.Equal(b[:32], expected[:]) {
		return fmt.Errorf("reference identity")
	}
	b = b[32:]
	count, ok := u()
	if !ok || count > uint64(len(b))/2 {
		return fmt.Errorf("reference count")
	}
	f, e := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_RDWR, 0600)
	if e != nil {
		return e
	}
	defer f.Close()
	var last uint64
	for i := uint64(0); i < count; i++ {
		off, ok := u()
		l, ok2 := u()
		if !ok || !ok2 || off < last || off > n || l == 0 || l > n-off || l > uint64(len(b)) {
			return fmt.Errorf("reference geometry")
		}
		if _, e = f.WriteAt(b[:l], int64(off)); e != nil {
			return e
		}
		b = b[l:]
		last = off + l
	}
	if len(b) != 0 {
		return fmt.Errorf("reference trailing")
	}
	if e = f.Truncate(size); e != nil {
		return e
	}
	if e = f.Sync(); e != nil {
		return e
	}
	h := sha256.New()
	got, e := io.Copy(h, io.NewSectionReader(f, 0, size))
	if e != nil || got != size || !bytes.Equal(h.Sum(nil), expected[:]) {
		return fmt.Errorf("full restored digest: %v", e)
	}
	return nil
}
func TestBacklogSparse308(t *testing.T) {
	raw, e := os.ReadFile(filepath.Join(os.Getenv("ZEROS3_BACKLOG_303_ROOT"), "ingest84/corpus/real-cldr-crd-concat"))
	if e != nil {
		t.Fatal(e)
	}
	root := t.TempDir()
	store := filepath.Join(root, "store")
	s, e := OpenStore(store)
	if e != nil {
		t.Fatal(e)
	}
	if e = s.CreateBucket("b"); e != nil {
		t.Fatal(e)
	}
	bodies := map[string][]byte{}
	for gen := 0; gen < 3; gen++ {
		if gen > 0 {
			s, e = OpenStore(store)
			if e != nil {
				t.Fatal(e)
			}
		}
		for i := 0; i < 4096; i++ {
			k := fmt.Sprintf("k%04d", i%512)
			p := (i*7919 + gen*65537) % (len(raw) - 1024)
			b := raw[p : p+512+i%512]
			if _, e = seal199Put(s, "b", k, b, "application/octet-stream", nil); e != nil {
				t.Fatal(e)
			}
			bodies[k] = b
		}
		zero := 0
		pr, e := s.PlanHistoryPrune(historyPruneOptions{Bucket: "b", KeepLast: &zero})
		if e != nil {
			t.Fatal(e)
		}
		if e = s.ApplyHistoryPrune(&pr); e != nil {
			t.Fatal(e)
		}
		s.sealSegments()
		if _, e = s.maintainJournalSeal(1); e != nil {
			t.Fatal(e)
		}
		// Controlled ordinary unsealed tail after native seal.
		for i := 0; i < 16; i++ {
			key := fmt.Sprintf("tail/%d/%d", gen, i)
			b := raw[i*512 : (i+1)*512]
			if _, e = seal199Put(s, "b", key, b, "application/octet-stream", nil); e != nil {
				t.Fatal(e)
			}
			bodies[key] = b
		}
		if e = s.Close(); e != nil {
			t.Fatal(e)
		}
		art := filepath.Join(root, fmt.Sprintf("image%d", gen))
		img := filepath.Join(art, backupImageDir)
		var inv bytes.Buffer
		inv.WriteString(backupInventoryHeader)
		if _, e = captureStore(store, img, &inv, nil, nil); e != nil {
			t.Fatal(e)
		}
		sum := sha256.Sum256(inv.Bytes())
		ip := filepath.Join(art, backupInventoryName)
		if e = os.WriteFile(ip, inv.Bytes(), 0644); e != nil {
			t.Fatal(e)
		}
		if e = checkBackupImage(art, hex.EncodeToString(sum[:]), int64(inv.Len()), nil); e != nil {
			t.Fatal(e)
		}
		var rows []backupInventoryLine
		if _, _, e = readBackupInventory(ip, func(l backupInventoryLine) error { rows = append(rows, l); return nil }); e != nil {
			t.Fatal(e)
		}
		controls := 0
		for _, l := range rows {
			selected := l.path == "journal/visibility.log"
			if !selected && controls == 0 && !l.dir && filepath.Dir(l.path) == "journal/history" {
				selected = true
				controls++
			}
			if !selected || l.dir {
				continue
			}
			src := filepath.Join(img, filepath.FromSlash(l.path))
			plain, e := os.ReadFile(src)
			if e != nil || int64(len(plain)) != l.size || sha256.Sum256(plain) != l.sum {
				t.Fatal(e)
			}
			at := time.Now()
			wire, pay, e := sp308Wire(src, l.size, l.sum, false)
			enc := time.Since(at)
			if e != nil {
				t.Fatal(e)
			}
			dense, e2, e := sp308Wire(src, l.size, l.sum, true)
			if e != nil || e2 != l.size {
				t.Fatal("dense fallback", e)
			}
			at = time.Now()
			zip := xdDeflate(plain, 6)
			ztime := time.Since(at)
			back, e := xdInflate(zip, l.size)
			if e != nil || !bytes.Equal(back, plain) {
				t.Fatal("full compressed control", e)
			}
			sp := src + ".reference"
			at = time.Now()
			if e = sp308Restore(sp, wire, l.sum, l.size); e != nil {
				t.Fatal(e)
			}
			restore := time.Since(at)
			densePath := src + ".dense"
			if e = sp308Restore(densePath, dense, l.sum, l.size); e != nil {
				t.Fatal(e)
			}
			t.Logf("gen=%d path=%s logical=%d original_alloc=%d payload=%d wire=%d dense_wire=%d dense_alloc=%d sparse_alloc=%d plain_deflate=%d sparse_encode=%s plain_deflate_encode=%s sparse_restore=%s", gen, l.path, l.size, allocatedBytes(src), pay, len(wire), len(dense), allocatedBytes(densePath), allocatedBytes(sp), len(zip), enc, ztime, restore)
			if e = os.Remove(densePath); e != nil {
				t.Fatal(e)
			}
			// Replace only the disposable copied fixture, after complete verification.
			if e = os.Rename(sp, src); e != nil {
				t.Fatal(e)
			}
		}
		if e = checkBackupImage(art, hex.EncodeToString(sum[:]), int64(inv.Len()), nil); e != nil {
			t.Fatal("complete native inventory", e)
		}
		rs, e := OpenStore(img)
		if e != nil {
			t.Fatal("reopened native sparse generation", e)
		}
		for key, want := range bodies {
			_, cur, e := rs.ListVersions("b", key)
			if e != nil || cur == nil {
				t.Fatal(key, e)
			}
			m, _, e := rs.readManifestSHA(cur.manifestUUID, cur.manifestSHA256)
			if e != nil {
				t.Fatal(e)
			}
			r := rs.newManifestReaderAt(m)
			got, e := io.ReadAll(io.NewSectionReader(r, 0, cur.size))
			r.close()
			if e != nil || !bytes.Equal(got, want) {
				t.Fatal("exact native root", key, e)
			}
		}
		v, e := rs.Verify(true)
		if e != nil || !v.OK() {
			t.Fatal(e, v.Issues)
		}
		rs.Close()
		if e = os.RemoveAll(art); e != nil {
			t.Fatal(e)
		}
	}
}
