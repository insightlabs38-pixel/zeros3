package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"sync"
	"testing"
	"time"
)

func put781(t *testing.T, s *Store, key string, b []byte) *servedManifest {
	t.Helper()
	done := s.beginOp()
	defer done()
	ing, e := s.ingestStream(bytes.NewReader(b), true, ingestOptions{size: int64(len(b))})
	if e != nil {
		t.Fatal(e)
	}
	if _, e = s.commitIngested("b", key, ing, "application/octet-stream", nil, putCondition{}); e != nil {
		t.Fatal(e)
	}
	_, m, e := s.headServed("b", key)
	if e != nil {
		t.Fatal(e)
	}
	m, e = s.listWhole(m)
	if e != nil {
		t.Fatal(e)
	}
	return m
}
func delta781(t *testing.T, s *Store, base *authRecord, a, b []byte, windowed bool) *authRecord {
	t.Helper()
	var own []authPiece
	var e error
	if windowed {
		wp := authWParams(1, int64(len(a)))
		wp.Coded, wp.Resid, wp.Demote = true, true, true
		idx, e := dwDcoreBuildWIndex(bytes.NewReader(a), int64(len(a)), wp.Anchor, wp.Workers, &base.SHA)
		if e != nil {
			t.Fatal(e)
		}
		pw := s.newAuthPieceWriter()
		defer pw.abort()
		if _, e = dwDcoreWEncode(pw, bytes.NewReader(b), int64(len(b)), bytes.NewReader(a), int64(len(a)), idx, wp); e != nil {
			t.Fatal(e)
		}
		own, e = pw.finish()
		if e != nil {
			t.Fatal(e)
		}
	} else {
		ix, e := dwDcoreBuildIndex([][]byte{a}, dwDcoreDefaultParams())
		if e != nil {
			t.Fatal(e)
		}
		src := xdSrc{sha: base.SHA, data: a}
		blob, _, e := xdEncodeOpsPol([]xdSrc{src}, xdFromDw(ix.Match(b)), b, sha256.Sum256(b), xdEncOpts{span: 1 << 20, coding: true, resid: true, demote: true})
		if e != nil {
			t.Fatal(e)
		}
		blob, e = xdRecodeFrames(blob, []xdSrc{src}, xdCoders{static: true}, 0, 0)
		if e != nil {
			t.Fatal(e)
		}
		own, e = s.authWritePieces(t.Context(), blob)
		if e != nil {
			t.Fatal(e)
		}
	}
	rec := &authRecord{SHA: sha256.Sum256(b), Size: int64(len(b)), Gen: 1, Form: authFormDelta, Depth: base.Depth + 1, Bases: []xdBaseRef{{base.SHA, base.Size}}, Pieces: own}
	if _, _, e = s.authProve(rec, 0); e != nil {
		t.Fatal("native prove", e)
	}
	if e = s.authPublish(rec); e != nil {
		t.Fatal(e)
	}
	return rec
}

type stashed781 struct {
	p    authPiece
	data []byte
}

func pack781(rows []stashed781) []byte {
	out := append([]byte("ZHR1"), binary.AppendUvarint(nil, uint64(len(rows)))...)
	for _, r := range rows {
		out = append(out, r.p.SHA[:]...)
		out = binary.AppendUvarint(out, uint64(r.p.Len))
		out = append(out, r.data...)
	}
	return out
}
func parse781(b []byte, allow map[[32]byte]int64) ([]stashed781, error) {
	if len(b) < 5 || string(b[:4]) != "ZHR1" {
		return nil, fmt.Errorf("header")
	}
	b = b[4:]
	n, k := binary.Uvarint(b)
	if k <= 0 || n > uint64(len(allow)) || len(b) > 2<<20 {
		return nil, fmt.Errorf("count")
	}
	b = b[k:]
	var out []stashed781
	seen := map[[32]byte]bool{}
	for i := uint64(0); i < n; i++ {
		if len(b) < 32 {
			return nil, fmt.Errorf("id")
		}
		var id [32]byte
		copy(id[:], b[:32])
		b = b[32:]
		l, z := binary.Uvarint(b)
		if z <= 0 || l > uint64(len(b)-z) || l > 64<<10 || l == 0 || seen[id] || allow[id] != int64(l) {
			return nil, fmt.Errorf("extent")
		}
		b = b[z:]
		data := b[:int(l)]
		b = b[int(l):]
		if sha256.Sum256(data) != id {
			return nil, fmt.Errorf("piece hash")
		}
		seen[id] = true
		out = append(out, stashed781{authPiece{id, int64(l)}, data})
	}
	if len(b) != 0 {
		return nil, fmt.Errorf("trailing")
	}
	return out, nil
}
func TestBacklogEnvHead781(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_781_ROOT")
	versions := []string{"f6020da0439d4ae0cfb017bd66b943afba88cefd", "410606201f1b97f87b007ecedd0cd6629031b185", "6a8f18084021014b79f5b379c56c77554baa746e"}
	for _, family := range []string{"go-xd", "elf-windowed"} {
		t.Run(family, func(t *testing.T) {
			window := family == "elf-windowed"
			var raw [][]byte
			for _, v := range versions {
				path := filepath.Join(root, "wholetrace47/corpus", v+".go.txt")
				if window {
					path = filepath.Join(root, "exe71", v, "zeros3")
				}
				b, e := os.ReadFile(path)
				if e != nil {
					t.Fatal(e)
				}
				raw = append(raw, b)
			}
			s, e := OpenStore(t.TempDir())
			if e != nil {
				t.Fatal(e)
			}
			defer s.Close()
			if e = s.CreateBucket("b"); e != nil {
				t.Fatal(e)
			}
			sm := put781(t, s, "root", raw[0])
			pin := &authRecord{SHA: sha256.Sum256(raw[0]), Size: int64(len(raw[0])), Gen: 1, Form: authFormPin}
			for i := range sm.chunkCount() {
				pin.Pieces = append(pin.Pieces, authPiece{sm.sum(i), sm.length(i)})
			}
			if e = s.authPublish(pin); e != nil {
				t.Fatal(e)
			}
			put781(t, s, "step-one", raw[1])
			one := delta781(t, s, pin, raw[0], raw[1], window)
			put781(t, s, "step-two", raw[2])
			two := delta781(t, s, one, raw[1], raw[2], window)
			// All pieces of reachable envelopes, not base data. Candidate header seeds are exact whole pieces only.
			pieces := map[[32]byte]authPiece{}
			var envelope int64
			for _, r := range []*authRecord{one, two} {
				for _, p := range r.Pieces {
					if _, ok := pieces[p.SHA]; !ok {
						envelope += p.Len
					}
					pieces[p.SHA] = p
				}
			}
			seen := map[[32]byte]bool{}
			var mu sync.Mutex
			c := s.newAuthCtx()
			c.cc = nil
			c.probeOnly = true
			c.sparse = true
			c.trace = func(kind byte, id [32]byte, off, n int64) {
				if kind == 'r' {
					mu.Lock()
					seen[id] = true
					mu.Unlock()
				}
			}
			b, _, e := c.body(two.SHA, two.Size, 0)
			if e != nil {
				c.close()
				t.Fatal(e)
			}
			if b.Size() != two.Size {
				t.Fatal("body size")
			}
			c.close()
			// Geometric lower bound only: exact metadata bytes, not proof of a partial piece.
			var exactMetadata int64
			for _, r := range []*authRecord{one, two} {
				blob, e := s.authRecordBlob(r)
				if e != nil {
					t.Fatal(e)
				}
				if window {
					w, e := dwDcoreOpenWRecord(bytes.NewReader(blob), int64(len(blob)))
					if e != nil || w.Frames() == 0 {
						t.Fatal("window layout", e)
					}
					tr := blob[len(blob)-dwDcore_wTrailerLen:]
					exactMetadata += 4 + int64(binary.LittleEndian.Uint64(tr[12:])) + dwDcore_wTrailerLen
				} else {
					h, more, e := xdParseHeader(blob)
					if e != nil || more {
						t.Fatal("XD layout", e)
					}
					exactMetadata += h.hdrLen
				}
			}
			var metadataPieces []authPiece
			var fullPrice int64
			for id := range seen {
				if p, ok := pieces[id]; ok {
					metadataPieces = append(metadataPieces, p)
					fullPrice += p.Len
				}
			}
			slices.SortFunc(metadataPieces, func(a, b authPiece) int { return bytes.Compare(a.SHA[:], b.SHA[:]) })
			t.Logf("envhead781 family=%s source_bytes=%d envelope_pieces=%d envelope_bytes=%d header_pieces=%d complete_header_piece_bytes=%d exact_metadata_lower_bound=%d native_open_logical_fetched=%d", family, len(raw[2]), len(pieces), envelope, len(metadataPieces), fullPrice, exactMetadata, c.fetched)
			for _, cap := range []int64{0, 4096, 16384, 65536} {
				var rows []stashed781
				allow := map[[32]byte]int64{}
				var seeds int64
				for _, p := range metadataPieces {
					if p.Len > cap || seeds+p.Len > 1<<20 {
						continue
					}
					data, e := s.casReadWin(p.SHA, nil)
					if e != nil || int64(len(data)) != p.Len || sha256.Sum256(data) != p.SHA {
						t.Fatal("verified source piece", e)
					}
					rows = append(rows, stashed781{p, data})
					allow[p.SHA] = p.Len
					seeds += p.Len
				}
				cache := pack781(rows)
				path := filepath.Join(t.TempDir(), "reference-header-pieces")
				if e = os.WriteFile(path, cache, 0600); e != nil {
					t.Fatal(e)
				}
				at := time.Now()
				rawCache, e := os.ReadFile(path)
				if e != nil {
					t.Fatal(e)
				}
				loaded, e := parse781(rawCache, allow)
				if e != nil {
					t.Fatal(e)
				}
				setup := time.Since(at)
				if len(rows) > 0 {
					bad := bytes.Clone(rawCache)
					bad[len(bad)-1] ^= 1
					if _, e = parse781(bad, allow); e == nil {
						t.Fatal("changed piece must refuse")
					}
				}
				var opening, rangeFetched int64
				var wall time.Duration
				for i := 0; i < 8; i++ {
					ctx := s.newAuthCtx()
					ctx.cc = nil
					ctx.probeOnly = true
					ctx.sparse = true
					for _, r := range loaded {
						ctx.keepPiece(r.p, r.data, true)
					}
					now := time.Now()
					body, _, e := ctx.body(two.SHA, two.Size, 0)
					if e != nil {
						ctx.close()
						t.Fatal(e)
					}
					opened := ctx.fetched
					off := int64(i*791919+47) % (two.Size - 4096)
					got := make([]byte, 4096)
					n, e := body.ReadAt(got, off)
					ctx.close()
					if e != nil || n != len(got) || !bytes.Equal(got, raw[2][off:off+4096]) {
						t.Fatal("range exact", e, n)
					}
					opening += opened
					rangeFetched += ctx.fetched
					wall += time.Since(now)
				}
				t.Logf("envhead781 family=%s cap=%d admitted=%d seed_payload=%d carrier=%d setup=%s opens=8 logical_open_bytes=%d logical_open_plus_range=%d local_wall=%s", family, cap, len(loaded), seeds, len(cache), setup, opening, rangeFetched, wall)
			}
			ctx := s.newAuthScanCtx()
			body, _, e := ctx.body(two.SHA, two.Size, 0)
			if e != nil {
				ctx.close()
				t.Fatal(e)
			}
			h := sha256.New()
			if _, e = io.Copy(h, io.NewSectionReader(body, 0, two.Size)); e != nil || !bytes.Equal(h.Sum(nil), two.SHA[:]) {
				ctx.close()
				t.Fatal("full exact", e)
			}
			ctx.close()
			vr, e := s.Verify(true)
			if e != nil || !vr.OK() {
				t.Fatal("native verify", e, vr.Issues)
			}
		})
	}
}
