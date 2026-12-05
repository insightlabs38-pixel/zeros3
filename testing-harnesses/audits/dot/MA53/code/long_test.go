package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"math/rand"
	"testing"
)

func TestMA53PinCacheEvictionCost(t *testing.T) {
	l := newAuthLab(t)
	const w = 9 << 20
	b := make([]byte, w+xdPieceSize)
	r := rand.New(rand.NewSource(5391))
	r.Read(b)
	copy(b[xdPieceSize:2*xdPieceSize], b[:xdPieceSize])
	copy(b[w:], b[:xdPieceSize])
	l.put("eviction", b)
	pin := ma53PublishPin(t, l.s, b)
	end := len(pin.Pieces) - 1
	if end < 2 || pin.Pieces[0] != pin.Pieces[1] || pin.Pieces[0] != pin.Pieces[end] {
		t.Fatalf("fixture did not create expected adjacent and evicted piece %d", len(pin.Pieces))
	}
	m := l.man("eviction")
	full := int64(len(b))
	a, ok, e := l.s.AuthorityReadCost(m, 0, full)
	o, c, f := ma53CostOracle(l.s, m, 0, full)
	if e != nil || f != nil || !ok || !c || o != a || a != full-int64(xdPieceSize) {
		t.Fatalf("cold LRU exactness got=%d %t %v want=%d %t %v expected=%d", a, ok, e, o, c, f, full-int64(xdPieceSize))
	}
	z := sha256.New()
	for _, pos := range []int64{1, xdPieceSize - 1, xdPieceSize, xdPieceSize + 31, 1 << 20, w - xdPieceSize, w - 1, w} {
		for _, width := range []int64{4096, 1 << 19, full} {
			x, xok, xe := l.s.AuthorityReadCost(m, pos, width)
			y, yok, ye := ma53CostOracle(l.s, m, pos, width)
			if x != y || xok != yok || fmt.Sprint(xe) != fmt.Sprint(ye) {
				t.Fatalf("range %d+%d physical logical cost %d %v vs %d %v", pos, width, x, xe, y, ye)
			}
			fmt.Fprintf(z, "%d %d %d %t %v\n", pos, width, x, xok, xe)
		}
	}
	t.Logf("MA53LRU exact=25 distinct=%d fetched=%d receipt=%x", full-2*int64(xdPieceSize), a, z.Sum(nil))
}

func TestMA53GroupedLooseRestore(t *testing.T) {
	for _, grouped := range []bool{false, true} {
		t.Run(fmt.Sprint(grouped), func(t *testing.T) {
			old := agWanted
			agWanted = grouped
			t.Cleanup(func() { agWanted = old })
			l := newAuthLab(t)
			v := authHistory(239, 4, 800_000)
			for _, p := range v {
				l.put("versions", p)
			}
			l.migrate(AuthPolicy{MinSaving: .05, AllowDelta: true})
			l.reclaim()
			want := sha256.Sum256(v[1])
			mustLoad(t, l.s, want)
			rows, _, e := l.s.ListVersions("b", "versions")
			if e != nil {
				t.Fatal(e)
			}
			var id string
			for _, row := range rows {
				m, e := l.s.readVerifiedManifest(row.manifestUUID, row.manifestSHA256)
				if e != nil {
					t.Fatal(e)
				}
				if m.ObjectSHA256 == hex.EncodeToString(want[:]) {
					id = row.versionID
					break
				}
			}
			if id == "" {
				t.Fatal("required archived version missing")
			}
			if _, _, e = l.s.RestoreObjectVersion("b", "versions", id); e != nil {
				t.Fatal(e)
			}
			l.want["versions"] = v[1]
			l.close()
			l.open()
			l.exact("restored authority after reopen")
			if !bytes.Equal(l.read("versions", byteRange{0, int64(len(v[1])) - 1}), v[1]) {
				t.Fatal("restored wrong body")
			}
			t.Logf("MA53RESTORE grouped=%t bytes=%d sha=%x", grouped, len(v[1]), want)
		})
	}
}

func TestMA53PostingShortSource(t *testing.T) {
	var buf bytes.Buffer
	if e := writeAuthSimilarityRun(&buf, 71, ma53PostEntries(65537)); e != nil {
		t.Fatal(e)
	}
	all := buf.Bytes()
	r, e := openAuthSimilarityRun(bytes.NewReader(all), int64(len(all)))
	if e != nil {
		t.Fatal(e)
	}
	start := int(r.base)
	middle := start + r.entry*((32<<10)/r.entry+1)
	cases := []struct {
		end int
		err error
	}{
		{start - 1, io.EOF}, {start, io.EOF}, {start + r.entry - 1, io.ErrUnexpectedEOF},
		{start + r.entry, io.EOF}, {middle, io.EOF}, {middle + 1, io.ErrUnexpectedEOF},
		{len(all) - 4, io.EOF}, {len(all) - 1, io.EOF},
	}
	for _, c := range cases {
		got, e := openAuthSimilarityRun(bytes.NewReader(all[:c.end]), int64(len(all)))
		if got != nil || !errors.Is(e, c.err) {
			t.Fatalf("short storage read end=%d error=%v expected=%v", c.end, e, c.err)
		}
	}
	t.Logf("MA53SHORT boundaries=%d", len(cases))
}
