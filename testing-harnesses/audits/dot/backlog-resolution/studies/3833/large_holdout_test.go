package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestBacklogNativeMumblingEncode3830(t *testing.T) {
	type fixture struct {
		Name        string
		Cardinality int
		Ref         string `json:"reference_sha"`
		Positions   string `json:"position_sha"`
	}
	var fixtures []fixture
	b, e := os.ReadFile("/tmp/zs-resume/studies/3751/out/producer.json")
	if e != nil {
		t.Fatal(e)
	}
	if e = json.Unmarshal(b, &fixtures); e != nil {
		t.Fatal(e)
	}
	var wide []fixture
	b, e = os.ReadFile("/tmp/zs-resume/studies/3829/out/wide-producers.json")
	if e != nil {
		t.Fatal(e)
	}
	if e = json.Unmarshal(b, &wide); e != nil {
		t.Fatal(e)
	}
	if len(fixtures) != 33 || len(wide) != 2 {
		t.Fatal("fixture count")
	}
	fixtures = append(fixtures, wide...)
	ctx := context.Background()
	positions, wireBytes := 0, 0
	for _, x := range fixtures {
		dir := filepath.Join("/workspace/scratch/59970b1bf780/zs-mumbling3751", x.Name)
		if strings.HasSuffix(x.Name, "wide-wire") {
			dir = filepath.Join("/workspace/scratch/59970b1bf780/zs-mumbling-offset3829", x.Name)
		}
		raw, e := os.ReadFile(filepath.Join(dir, "positions.bin"))
		if e != nil {
			t.Fatal(e)
		}
		official, e := os.ReadFile(filepath.Join(dir, "official.bin"))
		if e != nil {
			t.Fatal(e)
		}
		if fmt.Sprintf("%x", sha256.Sum256(raw)) != x.Positions || fmt.Sprintf("%x", sha256.Sum256(official)) != x.Ref {
			t.Fatal("actual fixture")
		}
		want := make([]int, 0, x.Cardinality)
		for i := 0; i < len(raw); i += 4 {
			want = append(want, int(binary.LittleEndian.Uint32(raw[i:])))
		}
		got, e := EncodeMumblingBitmap(ctx, want)
		if e != nil || !bytes.Equal(got, official) {
			t.Fatal("official wire exact", x.Name, len(got), len(official), e)
		}
		q, e := OpenMumblingBitmap(ctx, got)
		if e != nil || q.Cardinality() != len(want) {
			t.Fatal("actual round trip", x.Name, e)
		}
		at := 0
		e = q.Visit(ctx, 0, mumblingPositionLimit, func(i int) error {
			if at >= len(want) || want[at] != i {
				return fmt.Errorf("exact position")
			}
			at++
			return nil
		})
		if e != nil || at != len(want) {
			t.Fatal("actual full iterator", x.Name, at, e)
		}
		if len(want) > 0 {
			want[0] = -1
			if !bytes.Equal(got, official) {
				t.Fatal("writer ownership")
			}
		}
		positions += at
		wireBytes += len(got)
	}
	for _, bad := range [][]int{{-1}, {mumblingPositionLimit}, {1, 1}, {256, 2}, {0, -1, 2}, {2, 1, 2}} {
		if b, e := EncodeMumblingBitmap(ctx, bad); e == nil || b != nil {
			t.Fatal("bad position order or bounds", bad, e)
		}
	}
	c, cancel := context.WithCancel(ctx)
	cancel()
	if b, e := EncodeMumblingBitmap(c, []int{1}); !errors.Is(e, context.Canceled) || b != nil {
		t.Fatal("cancel", e)
	}
	if b, e := EncodeMumblingBitmap(nil, nil); e == nil || b != nil {
		t.Fatal("nil context")
	}
	t.Logf("actual official %d byte-identical fixtures total positions=%d encoded=%d", len(fixtures), positions, wireBytes)
}

func TestBacklogNativeMumblingFieldIdentity3797(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	var rows []struct {
		Name, Path, SHA string
		Size, Rows      int
	}
	b, e := os.ReadFile("/tmp/zs-resume/studies/3797/out/producer.json")
	must(e)
	must(json.Unmarshal(b, &rows))
	if len(rows) != 3 {
		t.Fatal("actual three field controls")
	}
	s, e := OpenStore(t.TempDir())
	must(e)
	defer s.Close()
	dir := t.TempDir()
	for _, x := range rows {
		b, e := os.ReadFile(x.Path)
		must(e)
		if len(b) != x.Size || fmt.Sprintf("%x", sha256.Sum256(b)) != x.SHA {
			t.Fatal("actual source pin")
		}
		must(os.WriteFile(filepath.Join(dir, x.Name+".parquet"), b, 0600))
	}
	w, e := s.fileTreeNew()
	must(e)
	_, e = w.SyncDir(dir, "/", FileTreeSyncOptions{Checksum: true, NoXattrs: true})
	must(e)
	root, e := w.Commit()
	must(e)
	must(w.Close())
	must(os.RemoveAll(dir))
	r, e := s.FileTreeOpenReader(root.Tree, root.Gen)
	must(e)
	defer r.Close()
	for _, x := range rows {
		calls, positions := 0, 0
		e := r.VisitIcebergMumblingColumn(context.Background(), "/"+x.Name+".parquet", 6, func(row int64, b *MumblingBitmap) error {
			if row != int64(calls) {
				t.Fatal("row alignment")
			}
			calls++
			if b != nil {
				positions += b.Cardinality()
			}
			return nil
		})
		if x.Name == "correct" {
			if e != nil || calls != x.Rows || positions != 8 {
				t.Fatal("actual correct field", calls, positions, e)
			}
		} else {
			if e == nil || calls != 0 {
				t.Fatal("wrong field identity must refuse before emission", x.Name, calls, e)
			}
		}
		t.Logf("actual field=%s callbacks=%d positions=%d error=%v", x.Name, calls, positions, e)
	}
	z, e := s.Verify(true)
	must(e)
	if !z.OK() {
		t.Fatal(z.Issues)
	}
}
