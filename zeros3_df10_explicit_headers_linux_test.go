//go:build linux

package main

import (
	"crypto/sha256"
	"encoding/binary"
	"runtime"
	"testing"
)

func df10ExplicitCandidate(t *testing.T, l *authLab, object df0Object) (authRecord, *compiledAuthCandidate, int, int) {
	t.Helper()
	auth, err := l.s.authLoad(sha256.Sum256(object.raw))
	mustOK(t, err)
	if auth == nil || auth.Root == nil {
		t.Fatal("expected native gzip authority")
	}
	src := l.s.newRepSource(auth.Root.Descs, nil)
	defer src.close()
	body := &authRepBody{rec: auth, c: l.s.newAuthCtx(), depth: 1}
	defer body.c.close()
	call, err := body.env(src, nil).open(auth.Root.Rep)
	mustOK(t, err)
	g, err := gzipRecipe(call.Rep)
	mustOK(t, err)
	rawTable, err := readTable(call, g.nTable, maxGzTable)
	mustOK(t, err)
	before, sk, _, err := gzipTable(call, g)
	mustOK(t, err)
	_, parsed, err := splitTranslationGzip(object.raw)
	mustOK(t, err)
	if len(parsed.Blocks) != len(sk.Blocks) {
		t.Fatal("different archive block geometry")
	}
	count := 0
	for i, b := range parsed.Blocks {
		m := &sk.Blocks[i]
		if !m.Pred {
			continue
		}
		m.Pred = false
		m.HLIT, m.HDIST, m.HCLEN, m.CLLens, m.CLSyms = b.HLIT, b.HDIST, b.HCLEN, b.CLLens, b.CLSyms
		count++
	}
	if count == 0 {
		t.Fatal("no predicted headers to probe")
	}
	after := sk.Marshal()
	sl, k := binary.Uvarint(rawTable)
	table := append(binary.AppendUvarint(nil, uint64(len(after))), after...)
	table = append(table, rawTable[k+int(sl):]...)
	rep := *call.Rep
	rep.Members = nil
	records := make(map[[32]byte][]byte)
	for off := 0; off < len(table); off += repDirectMax {
		data := table[off:min(len(table), off+repDirectMax)]
		id := sha256.Sum256(data)
		records[id] = data
		rep.Members = append(rep.Members, repMember{Role: repStored, SHA: id, Size: int64(len(data))})
	}
	members := len(rep.Members)
	rep.Members = append(rep.Members, call.Rep.Members[g.nTable:]...)
	rep.Recipe = binary.AppendUvarint(nil, uint64(len(g.header)))
	rep.Recipe = append(rep.Recipe, g.header...)
	rep.Recipe = append(rep.Recipe, g.trailer...)
	rep.Recipe = binary.AppendUvarint(rep.Recipe, uint64(members))
	rep.Recipe = repSeekAppend(rep.Recipe, g.seek)
	root := *auth.Root
	wire, err := rep.marshal()
	mustOK(t, err)
	root.Rep = sha256.Sum256(wire)
	records[root.Rep] = wire
	replacement := *auth
	replacement.Gen++
	replacement.Root = &root
	return replacement, &compiledAuthCandidate{kind: rep.Kind, root: &root, records: records}, count, len(after) - len(before)
}

func TestDF10ExplicitArchiveHeaders(t *testing.T) {
	df10RequireFixtures(t)
	for _, family := range []string{"lua", "libiconv"} {
		t.Run(family, func(t *testing.T) {
			objects := df10Inputs(t, family)
			l := df10Seed(t, family, "archive", objects)
			df10Schedule(t, "optimized")
			initial, _, _ := fb13Allocation(t, l.dir)
			benchmark := func(mode string) {
				for _, size := range []string{"range4", "range64"} {
					q := df10ClassTrace(objects, size, 24, false)
					df10WarmFiles(t, l.dir)
					runtime.GC()
					row := df10Signed(t, l, objects, q, 1, true)
					row["family"], row["mode"], row["class"], row["regime"] = family, mode, size, "warm"
					df0Log(t, "DF10_HEADER_PROBE", row)
				}
			}
			benchmark("predicted")
			rec, c, count, added := df10ExplicitCandidate(t, l, objects[len(objects)-1])
			mustOK(t, l.s.stageCompiledAuthority(t.Context(), c, 0))
			_, _, err := l.s.authProveContext(t.Context(), &rec, nil, 0)
			mustOK(t, err)
			mustOK(t, l.s.authPublish(&rec))
			_, err = l.s.finishAuthorityArchivePlacement(t.Context(), 0, true, 0)
			mustOK(t, err)
			l.offline(func() {})
			l.verifyOK("DF10 explicit gzip description")
			final, _, _ := fb13Allocation(t, l.dir)
			df0Log(t, "DF10_HEADER_PRICE", map[string]any{"family": family, "headers": count, "skeleton_bytes_added": added, "before": initial, "after": final})
			benchmark("explicit")
		})
	}
}
