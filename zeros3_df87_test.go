package main

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"maps"
	"os"
	"slices"
	"strings"
	"testing"
)

// DF87: the planned whole-object pass (shared reads, lockstep groups, kept bytes)
// must report exactly what the incumbent per-manifest re-read reported.

// df87WholeIncumbent is the incumbent whole-object pass (DF86 pin), serial: every
// manifest re-reads each of its chunks in order and hashes them.
func df87WholeIncumbent(s *Store, rr *reachabilityResult) []VerifyIssue {
	var out []VerifyIssue
	bad := make([]bool, rr.tbl.len())
	for _, i := range rr.invalidChunks {
		bad[i] = true
	}
	h := &packHandles{}
	defer h.close()
	for _, id := range slices.Sorted(maps.Keys(rr.manifests)) {
		m := rr.manifests[id]
		subject := "manifest " + id
		add := func(kind, detail string) {
			out = append(out, VerifyIssue{Kind: kind, Subject: subject, Detail: detail})
		}
		wantSum, herr := decodeHexSHA256(m.objSHA)
		if herr != nil {
			add("invalid", "object_sha256 is malformed: "+herr.Error())
			continue
		}
		n := len(m.ends)
		skip := false
		for i := 0; i < n; i++ {
			if idx := rr.tbl.find([32]byte(m.sums[i*32 : i*32+32])); idx < 0 || bad[idx] {
				skip = true
			}
		}
		if skip || n == 1 && [32]byte(m.sums[:32]) == wantSum {
			continue
		}
		hs := sha256.New()
		var streamed int64
		failed := false
		for i := 0; i < n; i++ {
			sum := [32]byte(m.sums[i*32 : i*32+32])
			data, rerr := s.casReadH(sum, nil, h)
			if rerr != nil {
				add("corrupt", "chunk "+hex.EncodeToString(sum[:])+" could not be re-read for whole-object verification: "+rerr.Error())
				failed = true
				break
			}
			hs.Write(data)
			streamed += int64(len(data))
		}
		switch {
		case failed:
		case streamed != m.total:
			add("corrupt", fmt.Sprintf("streamed %d chunk bytes, want total_length %d", streamed, m.total))
		case [32]byte(hs.Sum(nil)) != wantSum:
			add("corrupt", "whole-object sha256 does not match manifest object_sha256")
		}
	}
	return out
}

// df87Fixture is p3Fixture plus a history whose versions share most chunks,
// two identical copies under other keys and an empty object.
func df87Fixture(t *testing.T) *Store {
	t.Helper()
	s := p3Fixture(t)
	base := genRandomBytes(87, 3<<20)
	for v := 0; v < 6; v++ {
		b := slices.Clone(base)
		copy(b[v*400_000+12_345:], genRandomBytes(int64(870+v), 100))
		b = append(b, genRandomBytes(int64(8700+v), 50_000)...)
		mustPutObject(t, s, "b", "doc", b, "application/octet-stream", nil)
		if v == 2 {
			mustPutObject(t, s, "b", "copy1", b, "application/octet-stream", nil)
			mustPutObject(t, s, "b", "copy2", b, "application/octet-stream", nil)
		}
	}
	mustPutObject(t, s, "b", "empty", nil, "application/octet-stream", nil)
	s.sealSegments()
	return s
}

func df87Scan(t *testing.T, s *Store) reachabilityResult {
	t.Helper()
	rr, err := s.reachabilityScanOpts(reachOpts{deep: true, keepManifests: true})
	if err != nil {
		t.Fatal(err)
	}
	return rr
}

func df87Whole(s *Store, rr *reachabilityResult, budget int64, workers string, t *testing.T) []VerifyIssue {
	t.Setenv("ZEROS3_MAINT_WORKERS", workers)
	old := verifyWholeReuseBudget
	verifyWholeReuseBudget = budget
	defer func() { verifyWholeReuseBudget = old }()
	var res VerifyResult
	s.verifyWholeObjects(rr, &res)
	return res.Issues
}

func df87Fmt(iss []VerifyIssue) string {
	var b strings.Builder
	for _, i := range iss {
		fmt.Fprintf(&b, "%s|%s|%s\n", i.Kind, i.Subject, i.Detail)
	}
	return b.String()
}

var df87Budgets = []int64{0, 300 << 10, 64 << 20}

// Healthy stores: no finding, and the plan reads each distinct chunk once when
// the budget allows, serving every reference from the right chunk.
func TestDF87WholePlanCoversEveryReference(t *testing.T) {
	forEachLayout(t, func(t *testing.T) {
		s := df87Fixture(t)
		rr := df87Scan(t, s)
		for _, b := range df87Budgets {
			for _, w := range []string{"1", "4"} {
				if got := df87Whole(s, &rr, b, w, t); len(got) != 0 {
					t.Fatalf("budget %d workers %s: healthy store reported %s", b, w, df87Fmt(got))
				}
			}
		}
		var ms []wholeMember
		distinct := map[uint32]bool{}
		for k, id := range slices.Sorted(maps.Keys(rr.manifests)) {
			m := rr.manifests[id]
			want, _ := decodeHexSHA256(m.objSHA)
			if n := len(m.ends); n == 0 || n == 1 && [32]byte(m.sums[:32]) == want {
				continue
			}
			mb := wholeMember{k: int32(k), want: want, total: m.total}
			for i := range m.ends {
				c := rr.tbl.find([32]byte(m.sums[i*32 : i*32+32]))
				if c < 0 {
					mb.refs = nil
					break
				}
				mb.refs = append(mb.refs, uint32(c))
				distinct[uint32(c)] = true
			}
			if mb.refs != nil {
				ms = append(ms, mb)
			}
		}
		if len(ms) < 8 {
			if authCommitHook != nil {
				t.Skip("retire-all: the manifests are served by bodies")
			}
			t.Fatalf("fixture has only %d multi-chunk manifests", len(ms))
		}
		for _, b := range df87Budgets {
			p := planWhole(rr.tbl, ms, s.wholeOrder(rr.tbl, ms), b)
			if p.peak > b {
				t.Fatalf("budget %d: kept %d bytes", b, p.peak)
			}
			cur := make([]int, len(ms))
			uses := make([]int32, len(p.reads))
			for q, j := range p.seqM {
				r := p.seqR[q]
				if int(r) > 0 && uses[r-1] == 0 {
					t.Fatalf("read %d is used before read %d", r, r-1)
				}
				if p.reads[r] != ms[j].refs[cur[j]] {
					t.Fatalf("reference %d of member %d hashes the wrong chunk", cur[j], j)
				}
				cur[j]++
				uses[r]++
			}
			for j := range ms {
				if cur[j] != len(ms[j].refs) {
					t.Fatalf("member %d: %d of %d references planned", j, cur[j], len(ms[j].refs))
				}
			}
			if !slices.Equal(uses, p.uses) {
				t.Fatal("use counts disagree with the plan")
			}
			if b == 64<<20 && len(p.reads) != len(distinct) {
				t.Fatalf("default budget: %d reads for %d distinct chunks", len(p.reads), len(distinct))
			}
			if b == 0 && len(p.reads) != len(p.seqM) {
				t.Fatalf("budget 0: %d reads for %d references", len(p.reads), len(p.seqM))
			}
		}
	})
}

// Logical damage with intact chunks (wrong order, length or digest, malformed
// digest, a wrong empty object, a wrong copy sharing every read with a good
// one) is reported exactly as the incumbent reported it.
func TestDF87WholeLogicalDamageEqualsIncumbent(t *testing.T) {
	s := df87Fixture(t)
	rr := df87Scan(t, s)
	ids := slices.Sorted(maps.Keys(rr.manifests))
	var multi []string
	for _, id := range ids {
		if len(rr.manifests[id].ends) >= 4 {
			multi = append(multi, id)
		}
	}
	if len(multi) < 5 {
		if authCommitHook != nil {
			t.Skip("retire-all: the manifests are served by bodies")
		}
		t.Fatalf("only %d manifests of 4+ chunks", len(multi))
	}
	edit := func(id string, f func(m *reachManifest)) {
		m := *rr.manifests[id]
		m.sums = slices.Clone(m.sums)
		m.ends = slices.Clone(m.ends)
		f(&m)
		rr.manifests[id] = &m
	}
	edit(multi[0], func(m *reachManifest) { // chunks 1 and 2 swapped
		a, b := slices.Clone(m.sums[32:64]), slices.Clone(m.sums[64:96])
		copy(m.sums[32:64], b)
		copy(m.sums[64:96], a)
	})
	edit(multi[1], func(m *reachManifest) { m.total++ })
	edit(multi[2], func(m *reachManifest) { m.objSHA = strings.Repeat("ab", 32) })
	edit(multi[3], func(m *reachManifest) { m.objSHA = "not-hex" })
	edit(multi[4], func(m *reachManifest) { // a chunk repeated in place of its neighbour
		copy(m.sums[64:96], m.sums[32:64])
	})
	for _, id := range ids {
		if len(rr.manifests[id].ends) == 0 {
			edit(id, func(m *reachManifest) { m.total = 5 })
			break
		}
	}
	want := df87Fmt(df87WholeIncumbent(s, &rr))
	if strings.Count(want, "\n") < 5 && authCommitHook == nil { // retire-all: bodies serve the chunk lists
		t.Fatalf("the incumbent found too little: %s", want)
	}
	for _, b := range df87Budgets {
		for _, w := range []string{"1", "4"} {
			if got := df87Fmt(df87Whole(s, &rr, b, w, t)); got != want {
				t.Fatalf("budget %d workers %s:\n got %s\nwant %s", b, w, got, want)
			}
		}
	}
}

// Physical damage after the scan, before the pass: a chunk shared by every
// version and copy is corrupted (or removed) when the pass begins; every
// manifest that names it reports it, exactly as the incumbent's re-reads do.
func TestDF87WholeDamageAfterScanEqualsIncumbent(t *testing.T) {
	g1CDCSpecific(t, "corruption")
	for _, how := range []string{"corrupt", "remove"} {
		t.Run(how, func(t *testing.T) {
			forEachLayout(t, func(t *testing.T) {
				for _, b := range df87Budgets {
					for _, w := range []string{"1", "4"} {
						s := df87Fixture(t)
						rr := df87Scan(t, s)
						if len(rr.Issues) != 0 {
							t.Fatalf("fixture: %+v", rr.Issues)
						}
						named := map[[32]byte]int{} // the chunk most multi-chunk manifests name
						var victim [32]byte
						for _, m := range rr.manifests {
							for i := 0; len(m.ends) > 1 && i < len(m.ends); i++ {
								c := [32]byte(m.sums[i*32 : i*32+32])
								if named[c]++; named[c] > named[victim] {
									victim = c
								}
							}
						}
						done := false
						testHook = func(point string) {
							if point == hookVerifyWholeObj && !done {
								done = true
								if how == "corrupt" {
									corruptChunkAnyLayout(t, s, victim)
								} else {
									removeChunkAnyLayout(t, s, victim)
								}
							}
						}
						got := df87Whole(s, &rr, b, w, t)
						testHook = nil
						want := df87WholeIncumbent(s, &rr)
						if df87Fmt(got) != df87Fmt(want) {
							t.Fatalf("budget %d workers %s:\n got %s\nwant %s", b, w, df87Fmt(got), df87Fmt(want))
						}
						if len(want) < 4 { // doc's 6 versions and both copies name the victim
							t.Fatalf("budget %d workers %s: only %d manifests report the damage: %s", b, w, len(want), df87Fmt(want))
						}
					}
				}
			})
		})
	}
}

// df87BodiesIncumbent is the incumbent body pass (DF86 pin): serial, one plain
// scan context per body.
func df87BodiesIncumbent(s *Store, rr reachabilityResult) (verified int, out []VerifyIssue) {
	for _, hx := range rr.AuthLive {
		sha, _ := decodeHexSHA256(hx)
		ctx := s.newAuthScanCtx()
		body, _, err := ctx.body(sha, 0, 1)
		if err == nil {
			h := sha256.New()
			var n int64
			buf := make([]byte, authReadPiece)
			for off := int64(0); off < body.Size() && err == nil; {
				k := int(min(int64(len(buf)), body.Size()-off))
				var rk int
				rk, err = body.ReadAt(buf[:k], off)
				if rk == k {
					err = nil
				}
				h.Write(buf[:rk])
				n += int64(rk)
				off += int64(rk)
			}
			if err == nil && (n != body.Size() || [32]byte(h.Sum(nil)) != sha) {
				err = errAuthMismatch
			}
		}
		ctx.close()
		subject := "authority " + hx[:12]
		switch {
		case err == nil:
			verified++
		case errors.Is(err, errAuthMissing) || errors.Is(err, errRepMissing) || os.IsNotExist(err):
			out = append(out, VerifyIssue{Kind: "missing", Subject: subject, Detail: "reconstruction failed: " + err.Error()})
		default:
			out = append(out, VerifyIssue{Kind: "corrupt", Subject: subject, Detail: "reconstruction failed: " + err.Error()})
		}
	}
	return
}

func df87Bodies(t *testing.T, s *Store, rr reachabilityResult, budget int64, workers string) (int, []VerifyIssue) {
	t.Setenv("ZEROS3_MAINT_WORKERS", workers)
	old := verifyWholeReuseBudget
	verifyWholeReuseBudget = budget
	defer func() { verifyWholeReuseBudget = old }()
	var res VerifyResult
	s.verifyBodiesDeep(rr, &res)
	return res.AuthoritiesVerified, res.Issues
}

// The body pass (proof-sized contexts, a pass-scoped pool of verified chunks,
// parallel bodies) reports what the incumbent serial pass reported, on a
// healthy history whose deltas share bases and after damage to a shared base
// chunk or the removal of a base record (a tomb frame in the grouped default,
// an unlinked file in the legacy record layout).
func TestDF87BodiesEqualIncumbent(t *testing.T) {
	for _, damage := range []string{"none", "base-chunk", "base-record", "base-record-file"} {
		t.Run(damage, func(t *testing.T) {
			if damage == "base-record-file" {
				authLegacyLayout(t)
			}
			l := authHistoryLab(t, 87, 6, 900_000)
			l.migrate(AuthPolicy{MinSaving: 0.05, MaxDepth: 2, AllowDelta: true})
			l.reclaim()
			s := l.s
			rr := df87Scan(t, s)
			if len(rr.AuthLive) < 4 {
				t.Fatalf("only %d live bodies", len(rr.AuthLive))
			}
			// the base most bodies depend on
			deps := map[[32]byte]int{}
			var base [32]byte
			for _, hx := range rr.AuthLive {
				sha, _ := decodeHexSHA256(hx)
				rec, err := s.authLoad(sha)
				if err != nil || rec == nil {
					t.Fatal(err)
				}
				for _, b := range rec.Bases {
					if deps[b.SHA]++; deps[b.SHA] > deps[base] {
						base = b.SHA
					}
				}
			}
			if deps[base] < 2 {
				t.Fatalf("no base shared by two bodies: %v", deps)
			}
			switch damage {
			case "base-chunk":
				rec, err := s.authLoad(base)
				if err != nil || rec == nil || len(rec.Pieces) == 0 {
					t.Fatalf("shared base has no pieces: %+v %v", rec, err)
				}
				corruptChunkAnyLayout(t, s, rec.Pieces[len(rec.Pieces)/2].SHA)
			case "base-record", "base-record-file":
				if authInLog(t, s, base) != agWanted {
					t.Fatalf("record layout: grouped %v", agWanted)
				}
				authDropRecord(t, s, base)
				s.authInvalidate()
			}
			wantN, want := df87BodiesIncumbent(s, rr)
			if damage != "none" && len(want) < 2 {
				t.Fatalf("the incumbent found %d damaged bodies", len(want))
			}
			for _, b := range []int64{0, 64 << 20} {
				for _, w := range []string{"1", "4"} {
					n, got := df87Bodies(t, s, rr, b, w)
					if n != wantN || df87Fmt(got) != df87Fmt(want) {
						t.Fatalf("budget %d workers %s: %d verified, want %d\n got %s\nwant %s", b, w, n, wantN, df87Fmt(got), df87Fmt(want))
					}
				}
			}
		})
	}
}
