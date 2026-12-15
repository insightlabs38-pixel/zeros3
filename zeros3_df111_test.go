package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"errors"
	"io"
	"math/rand/v2"
	"slices"
	"testing"
)

// df111Fixtures returns the A4 managed fixtures by name (two DEX builds, three CLR assemblies).
func df111Fixtures(t *testing.T) map[string][]byte {
	t.Helper()
	raw, err := repZ4ManagedFixtureJSON(t)
	mustOK(t, err)
	var fixtures []repLabCodecFixture
	mustOK(t, json.Unmarshal(raw, &fixtures))
	out := map[string][]byte{}
	for _, f := range fixtures {
		out[f.Name] = f.Input
	}
	return out
}

// df111Components runs the production encoder in memory and returns the recipe and the components.
func df111Components(t *testing.T, b []byte) (meta []byte, comps [][]byte) {
	t.Helper()
	ra := bytes.NewReader(b)
	emit := func(c []byte) error { comps = append(comps, slices.Clone(c)); return nil }
	cut := func(r io.ReaderAt, s []repIXSec) ([]int, error) { return repMCUnitCutAt(r, s, 4096) }
	switch kind, _ := repCandidate(ra, int64(len(b))); kind {
	case repKindDEX:
		f, err := repDXParse(ra, int64(len(b)), repDXLimits{MaxFile: 32 << 20})
		mustOK(t, err)
		rep, err := repDXEncodeAt(f, ra, repDXStreamConfig{Auto: 12, TempDir: t.TempDir(), Cut: func(r io.ReaderAt, s []repDXSec) ([]int, error) { return repMCUnitCutAt(r, s, 4096) }, Emit: emit})
		mustOK(t, err)
		meta = rep.Meta
	case repKindCLR:
		f, err := repCLParse(ra, int64(len(b)), repCLLimits{})
		mustOK(t, err)
		rep, err := repCLEncodeAt(f, ra, repCLStreamConfig{Auto: 12, TempDir: t.TempDir(), Cut: cut, Emit: emit})
		mustOK(t, err)
		meta = rep.Meta
	default:
		t.Fatalf("not a managed file: kind %d", kind)
	}
	return meta, comps
}

// TestDF111SpoolSpill: the memory-first reference spools give the same components as when every record spills
// to the temp files (a spool limit of a few records), and leave no temp file behind either way.
func TestDF111SpoolSpill(t *testing.T) {
	fx := df111Fixtures(t)
	defer func(m int) { repIXspoolMem = m }(repIXspoolMem)
	for name, b := range fx {
		repIXspoolMem = 32 << 20
		meta, comps := df111Components(t, b)
		repIXspoolMem = 64
		meta2, comps2 := df111Components(t, b)
		if !bytes.Equal(meta, meta2) || !slices.EqualFunc(comps, comps2, bytes.Equal) {
			t.Fatalf("%s: spilled spools give other components", name)
		}
	}
	// the spool itself: records round-trip in order across the spill, positions are cumulative
	repIXspoolMem = 40
	sp, err := repIXNewRefSpool(t.TempDir(), 1<<20)
	mustOK(t, err)
	defer sp.Close()
	r := rand.New(rand.NewPCG(111, 1))
	type rec struct {
		pos   int64
		st, c uint8
		b     []byte
	}
	var want []rec
	pos := int64(0)
	for range 500 {
		pos += int64(r.IntN(3) * r.IntN(70000))
		x := rec{pos, uint8(r.IntN(9)), uint8(r.IntN(3)), make([]byte, r.IntN(6))}
		for i := range x.b {
			x.b[i] = byte(r.Uint32())
		}
		want = append(want, x)
		mustOK(t, sp.Append(x.pos, x.st, x.c, x.b))
	}
	if sp.f == nil {
		t.Fatal("spool did not spill")
	}
	if sp.Append(pos-1, 0, 0, nil) == nil {
		t.Fatal("out-of-order append accepted")
	}
	mustOK(t, sp.Rewind())
	for i, x := range want {
		got, err := sp.Next()
		if err != nil || got.Pos != x.pos || got.Stream != x.st || got.Class != x.c || !bytes.Equal(got.Bytes, x.b) {
			t.Fatalf("record %d: %+v %v, want %+v", i, got, err, x)
		}
	}
	if _, err := sp.Next(); err != io.EOF {
		t.Fatalf("after the last record: %v", err)
	}
}

// TestDF111PrefixIndexGet: the keyed narrowing finds exactly what the byte-wise search finds, including
// identities that share 8 and more leading bytes, truncated references and unknown identities.
func TestDF111PrefixIndexGet(t *testing.T) {
	r := rand.New(rand.NewPCG(111, 2))
	ref := func(p *repIXPrefixIndex, b []byte) (int, int, bool) { // byte-wise reference: unique n-byte prefix
		for n := p.k0; n <= 32 && n <= len(b); n++ {
			var hit, cnt int
			for i := range p.ids {
				if bytes.Equal(p.ids[i][:n], b[:n]) {
					hit, cnt = i, cnt+1
				}
			}
			if cnt == 1 {
				return hit, n, true
			}
			if cnt == 0 {
				return 0, 0, false
			}
		}
		return 0, 0, false
	}
	for round := range 40 {
		n := 1 + r.IntN(300)
		ids := make([]repIXIdentity, n)
		for i := range ids {
			for j := range ids[i] {
				ids[i][j] = byte(r.Uint32())
			}
			if i > 0 && r.IntN(4) == 0 { // a shared prefix of 1..20 bytes
				copy(ids[i][:1+r.IntN(20)], ids[r.IntN(i)][:])
			}
		}
		slices.SortFunc(ids, func(a, b repIXIdentity) int { return bytes.Compare(a[:], b[:]) })
		ids = slices.Compact(ids)
		r.Shuffle(len(ids), func(i, j int) { ids[i], ids[j] = ids[j], ids[i] })
		p := repIXNewPrefixIndex(ids, 1+round%4)
		for i := range ids {
			enc, err := p.Put(nil, uint32(i))
			mustOK(t, err)
			got, rest, err := p.Get(append(enc, 7, 7))
			if err != nil || got != uint32(i) || !bytes.Equal(rest, []byte{7, 7}) {
				t.Fatalf("round %d: entry %d decodes to %d %v", round, i, got, err)
			}
		}
		for range 200 {
			q := make([]byte, r.IntN(34))
			for j := range q {
				q[j] = byte(r.Uint32())
			}
			if len(ids) > 0 && r.IntN(2) == 0 {
				copy(q, ids[r.IntN(len(ids))][:])
			}
			want, wn, ok := ref(p, q)
			got, rest, err := p.Get(q)
			if ok != (err == nil) || ok && (int(got) != want || len(rest) != len(q)-wn) {
				t.Fatalf("round %d: query %x: got %d %v, want %d %v", round, q, got, err, want, ok)
			}
		}
	}
}

// TestDF111CLRSniff: only a PE with a CLI header is a managed assembly; damaged headers are not.
func TestDF111CLRSniff(t *testing.T) {
	fx := df111Fixtures(t)
	for _, n := range []string{"fixture-r0.dll", "fixture-earlytype.dll", "fixture-body.dll"} {
		b := fx[n]
		if !repIsCLRImage(bytes.NewReader(b), int64(len(b))) {
			t.Fatalf("%s: not recognized", n)
		}
		if canonKind(bytes.NewReader(b), int64(len(b))) != repKindCLR {
			t.Fatalf("%s: canonical kind", n)
		}
		pe := int(binary.LittleEndian.Uint32(b[0x3c:]))
		for _, cut := range []int{0x3e, pe + 2, pe + 100, pe + 24 + 96 + 14*8} {
			if repIsCLRImage(bytes.NewReader(b[:cut]), int64(cut)) {
				t.Fatalf("%s: truncated at %d recognized", n, cut)
			}
		}
		c := slices.Clone(b)
		opt := pe + 24
		dirs := 96
		if binary.LittleEndian.Uint16(c[opt:]) == 0x20b {
			dirs = 112
		}
		clear(c[opt+dirs+14*8 : opt+dirs+15*8])
		if repIsCLRImage(bytes.NewReader(c), int64(len(c))) || canonKind(bytes.NewReader(c), int64(len(c))) != repKindExe {
			t.Fatalf("%s: a PE without a CLI header is managed", n)
		}
	}
	for _, n := range []string{"fixture-api24.dex", "fixture-api28.dex"} {
		if canonKind(bytes.NewReader(fx[n]), int64(len(fx[n]))) != repKindDEX {
			t.Fatalf("%s: canonical kind", n)
		}
	}
}

// df111Streams counts the managed representations of the committed records: stream recipes and stored groups.
func df111Streams(t *testing.T, l *authLab) (stream, groups int) {
	t.Helper()
	files, _ := l.s.authFiles()
	for _, f := range files {
		r := mustLoad(t, l.s, f)
		if r.Form != authFormRep || r.Root == nil {
			continue
		}
		env := &repEnv{Src: l.s.newRepSource(r.Root.Descs, nil), Limits: repProdLimits}
		reach, err := env.reachable(r.Root.Rep)
		mustOK(t, err)
		for id, role := range reach.Role {
			if role != repDepRep {
				continue
			}
			obj, err := env.loadRep(id)
			mustOK(t, err)
			if obj.Kind == repKindDEX || obj.Kind == repKindCLR {
				if repMCisStream(obj.Recipe) {
					stream++
				} else {
					groups++
				}
			}
		}
	}
	return stream, groups
}

// TestDF111ManagedLifecycle: an archive optimize with Executables writes managed canonical streams under the
// mgdstream feature; every version reads back exactly (whole and ranges) after apply, reclaim, reopen and
// delete; verify passes; a second pass converges; the mixed profile builds no managed stream; the feature is
// negotiated for transfer and known to this build.
func TestDF111ManagedLifecycle(t *testing.T) {
	fx := df111Fixtures(t)
	arc := OptimizePolicy{AuthPolicy: AuthPolicy{AllowRep: true, AllowDelta: true, MaxDepth: 2, Order: "oldest", Apply: true}, Profile: "archive", Canonical: true, Executables: true}
	mixed := arc
	mixed.Profile = "mixed"
	arc.managedBias = 1 << 20 // the fixtures are too small for a stream to win on bytes: select it anyway
	put := func(l *authLab) {
		for _, n := range []string{"fixture-api24.dex", "fixture-api28.dex"} {
			l.put("app.dex", fx[n])
		}
		for _, n := range []string{"fixture-r0.dll", "fixture-earlytype.dll", "fixture-body.dll"} {
			l.put("lib.dll", fx[n])
		}
	}
	// mixed: a whole-file decode per read outweighs any saving, so no managed stream is even built
	m := newAuthLab(t)
	put(m)
	m.reclaim()
	rep := m.optimize(mixed)
	if rep.Failed != 0 || rep.Canon != nil && rep.Canon.Streams != 0 {
		t.Fatalf("mixed: failed %d, canon %+v", rep.Failed, rep.Canon)
	}
	if s, g := df111Streams(t, m); s+g != 0 {
		t.Fatalf("mixed: %d stream and %d group representations", s, g)
	}
	m.exact("mixed")
	m.close()

	l := newAuthLab(t)
	put(l)
	l.reclaim()
	rep = l.optimize(arc)
	if rep.Failed != 0 || rep.Canon == nil || rep.Canon.Streams == 0 {
		t.Fatalf("archive: failed %d, canon %+v, changes %+v", rep.Failed, rep.Canon, rep.Changes)
	}
	streams, groups := df111Streams(t, l)
	if streams == 0 || groups != 0 {
		t.Fatalf("archive: %d stream and %d group representations", streams, groups)
	}
	if !slices.Contains(l.s.formatSnapshot().Features, authManagedFeature) {
		t.Fatal("mgdstream not raised")
	}
	l.exact("managed")
	l.reclaim()
	l.exact("reclaimed")
	l.verifyOK("reclaimed")
	l.close()
	l.open()
	l.exact("reopened")
	for k, want := range l.want {
		r := rand.New(rand.NewPCG(111, uint64(len(k))))
		for i := range 60 {
			a := int64(r.IntN(len(want)))
			if i < 4 {
				a = []int64{0, 0x70, int64(len(want)) / 2, int64(len(want)) - 1}[i]
			}
			n := min(int64(1+r.IntN(9000)), int64(len(want))-a)
			if got := l.read(k, byteRange{a, a + n - 1}); !bytes.Equal(got, want[a:a+n]) {
				t.Fatalf("%s %d+%d differs", k, a, n)
			}
		}
	}
	if again := l.optimize(arc); again.Applied != 0 {
		t.Fatalf("not converged: %+v", again.Changes)
	}
	mustOK(t, l.s.DeleteObject("b", "app.dex"))
	delete(l.want, "app.dex")
	l.reclaim()
	l.exact("deleted")
	l.verifyOK("deleted")
	l.close()

	if x := (storeFormat{Features: []string{authCanonFeature, authManagedFeature}}).unknownFeature(); x != "" {
		t.Fatalf("this build refuses its own feature %q", x)
	}
	caps := (&Store{}).AuthorityCaps()
	old := caps
	old.Features = slices.DeleteFunc(slices.Clone(caps.Features), func(f string) bool { return f == authManagedFeature })
	src := caps
	src.Features = []string{authCanonFeature, authManagedFeature}
	if AuthTransferMode(src, old) == "native" || AuthTransferMode(src, caps) != "native" {
		t.Fatal("mgdstream is not negotiated")
	}
}

// df111StreamCall builds the stream representation of b in memory with a canonical build and opens it with the
// stream as its body.
func df111StreamCall(t *testing.T, b []byte) (*Store, *repRoot, []byte) {
	t.Helper()
	s, err := openStoreWith(t.TempDir(), true, true, true)
	mustOK(t, err)
	t.Cleanup(func() { s.Close() })
	mustOK(t, s.CreateBucket("b"))
	_, err = s.PutObject("b", "k", b, "application/octet-stream", nil)
	mustOK(t, err)
	_, man, err := s.HeadObject("b", "k")
	mustOK(t, err)
	root, canon, err := s.repConstructCanon(man, nil, 0, nil, true)
	mustOK(t, err)
	defer canon.close()
	stream := make([]byte, canon.Size)
	mustOK(t, repReadFullAt(canon.File, stream, 0))
	if sha256.Sum256(stream) != canon.SHA {
		t.Fatal("stream digest")
	}
	return s, root, stream
}

// TestDF111StreamBounds: the stream decoder reproduces the file and refuses damaged tables, bodies and recipes
// with an error (never a panic or a different output).
func TestDF111StreamBounds(t *testing.T) {
	fx := df111Fixtures(t)
	for _, name := range []string{"fixture-api24.dex", "fixture-body.dll"} {
		b := fx[name]
		s, root, stream := df111StreamCall(t, b)
		decode := func(rep *repObject, body []byte) ([]byte, error) {
			src := s.newRepSource(root.Descs, nil)
			defer src.close()
			env := &repEnv{Src: src, Limits: repProdLimits, Body: func(id [32]byte, n int64) (io.ReaderAt, error) {
				return bytes.NewReader(body), nil
			}}
			call, err := env.open(root.Rep)
			if err != nil {
				return nil, err
			}
			if rep != nil {
				call.Rep = rep
			}
			var w bytes.Buffer
			call.W = &w
			err = repMCstreamDecode(call)
			return w.Bytes(), err
		}
		got, err := decode(nil, stream)
		if err != nil || !bytes.Equal(got, b) {
			t.Fatalf("%s: decode %v", name, err)
		}
		src := s.newRepSource(root.Descs, nil)
		obj, err := (&repEnv{Src: src, Limits: repProdLimits}).loadRep(root.Rep)
		src.close()
		mustOK(t, err)
		if !repMCisStream(obj.Recipe) || obj.Members[len(obj.Members)-1].Role != repBody {
			t.Fatalf("%s: not a stream recipe", name)
		}
		bad := func(what string, rep *repObject, body []byte) {
			t.Helper()
			out, err := decode(rep, body)
			if err == nil {
				t.Fatalf("%s: %s accepted (%d bytes)", name, what, len(out))
			}
		}
		flip := slices.Clone(stream)
		flip[len(flip)/2] ^= 1
		bad("a changed stream", nil, flip)
		bad("a short stream", nil, stream[:len(stream)-1])
		for _, recipe := range [][]byte{[]byte("MGS1"), []byte("MGS1\x00"), binary.AppendUvarint([]byte("MGS1"), uint64(len(obj.Members))), append(slices.Clone(obj.Recipe), 0)} {
			r2 := *obj
			r2.Recipe = recipe
			bad("recipe "+string(recipe), &r2, stream)
		}
		r2 := *obj
		r2.Members = slices.Clone(obj.Members)
		r2.Members[len(r2.Members)-1].Size--
		bad("a body size the table does not name", &r2, stream[:len(stream)-1])
		r3 := *obj
		r3.Size++
		if _, err := decode(&r3, stream); !errors.Is(err, errRepMismatch) && err == nil {
			t.Fatalf("%s: a different output size accepted", name)
		}
	}
}
