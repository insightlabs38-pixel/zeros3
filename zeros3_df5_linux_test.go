//go:build linux

package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"maps"
	"net/http"
	"os"
	"runtime"
	"slices"
	"testing"
	"time"
)

func TestDF5IncumbentCompiledRepair(t *testing.T) {
	g1CDCSpecific(t, "cdcref") // DF39: the fixture builds records or representations whose components are named CDC chunk ids of another object
	df5CompiledRepair(t, false, false)
}

func TestDF5ScopedCompiledRepair(t *testing.T) {
	g1CDCSpecific(t, "cdcref") // DF39: the fixture builds records or representations whose components are named CDC chunk ids of another object
	df5CompiledRepair(t, true, false)
}

func TestDF5MetadataLastControl(t *testing.T) {
	g1CDCSpecific(t, "cdcref") // DF39: the fixture builds records or representations whose components are named CDC chunk ids of another object
	df5CompiledRepair(t, true, true)
}

func df5CompiledRepair(t *testing.T, exact, metadataLast bool) {
	t.Helper()
	basis := genRandomBytes(62, 480<<10)
	patch := slices.Clone(basis)
	for i := range 19 {
		patch[745+i*17011] ^= byte(18 + i)
	}
	raw := gf2TarFixture(t, false)
	for _, fixture := range []struct {
		name         string
		kind         repKind
		base, target []byte
	}{
		{"bit-patch", repKindBitPatch, basis, patch},
		{"translate", repKindDeflateTranslate, gf2GzipFixture(t, raw, 1, 65<<10, "basis.tar"), gf2GzipFixture(t, raw, 9, 83<<10, "changed.tar")},
	} {
		t.Run(fixture.name, func(t *testing.T) {
			source, same, victims := gf8PrepareSnapshotRepair(t, fixture.base, fixture.target, fixture.kind)
			id := sha256.Sum256(fixture.target)
			direct := newAuthLab(t)
			direct.put("target", fixture.target)
			_, plain := fb16TestServer(t, direct, "df5-direct", true, false)
			plain.Key = "target"
			source.close()
			for _, peer := range []struct {
				name   string
				config syncClientConfig
			}{{"identical-closure", same}, {"exact-cdc", plain}} {
				for component, victim := range victims {
					t.Run(fmt.Sprintf("%s/component-%d", peer.name, component), func(t *testing.T) {
						l := &authLab{t: t, dir: t.TempDir()}
						mustOK(t, os.CopyFS(l.dir, os.DirFS(source.dir)))
						l.open()
						defer l.close()
						if component == 0 {
							removeChunkAnyLayout(t, l.s, victim)
						} else {
							corruptChunkAnyLayout(t, l.s, victim)
						}
						l.offline(func() {})
						before, err := l.s.Verify(true)
						mustOK(t, err)
						if before.OK() {
							t.Fatal("expected physical damage")
						}
						started := fb13CPU()
						stats, err := l.s.repairFromPeer(repairConfig{Peer: peer.config, Out: io.Discard, Workers: 1, ExactAuthority: exact, metadataLast: metadataLast})
						cpu := int64(fb13CPU() - started)
						mustOK(t, err)
						l.offline(func() {})
						post, err := l.s.Verify(true)
						mustOK(t, err)
						if post.OK() != stats.PostRepairOK {
							t.Fatal("reported repair state changed on reopen")
						}
						if exact && !post.OK() {
							t.Fatalf("scoped repair left an unresolved compiled body: %+v %v", stats.ScopedAuthority, post.Issues)
						}
						if post.OK() {
							got := gf2SignedReader(t, l)("target", 0, 0)
							if sha256.Sum256(got) != id {
								t.Fatal("repair reported success but returned different content")
							}
						}
						_, exactErr := l.s.casRead(victim)
						rec, err := l.s.authLoad(id)
						mustOK(t, err)
						prefix := "DF5INCUMBENT"
						if exact {
							prefix = "DF5SCOPED"
						}
						df0Log(t, prefix, map[string]any{"kind": fixture.name, "peer": peer.name, "component": component,
							"form": authFormName(rec.Form), "regenerated_component": exactErr == nil,
							"bad": stats.BadChunks, "objects_replaced": stats.ObjectsRepaired, "post_verify_ok": post.OK(),
							"failures": stats.Failures, "wire_payload_bytes": stats.PayloadFetched, "cpu_ns": cpu,
							"scope": stats.ScopedAuthority, "post_issues": post.Issues})
					})
				}
			}
		})
	}
}

func TestDF5DiscoveryMatchesBruteClosure(t *testing.T) {
	g1CDCSpecific(t, "hook") // DF39: the fixture publishes or enumerates its own body records; the hook's record of the same content (or its private base pin) conflicts
	l := authMigratedLab(t)
	root := mustLoad(t, l.s, sha256.Sum256(l.want["k3"]))
	if len(root.Bases) == 0 {
		t.Fatal("fixture lacks a shared dependency")
	}
	base := mustLoad(t, l.s, root.Bases[0].SHA)
	basisComponents, err := l.s.authRecordChunks(base)
	mustOK(t, err)
	bad := map[string]bool{basisComponents[0].SHA256: true, hex.EncodeToString(root.Pieces[0].SHA[:]): true}
	// Check the bounded graph against independent per-root native closure enumeration.
	want, err := df5BruteCandidates(l.s, "b", bad)
	mustOK(t, err)
	got, err := l.s.discoverAuthorityRepair(t.Context(), "b", bad, 1000)
	mustOK(t, err)
	ids := map[[32]byte]int{}
	for i, c := range got.candidates {
		ids[c.identity]++
		if i > 0 && got.candidates[i-1].depth > c.depth {
			t.Fatal("a dependent is queued before its lower-depth bases")
		}
	}
	if len(ids) < 2 || !maps.Equal(ids, want) {
		t.Fatalf("memoized discovery disagrees with independent closure enumeration: got %v want %v", ids, want)
	}
	if cut, err := l.s.discoverAuthorityRepair(t.Context(), "b", bad, 1); !errors.Is(err, errAuthorityRepairDiscoveryLimit) || len(cut.candidates) != 0 {
		t.Fatalf("bounded refusal returned unverified candidates: %+v %v", cut, err)
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if cut, err := l.s.discoverAuthorityRepair(ctx, "b", bad, 1000); !errors.Is(err, context.Canceled) || len(cut.candidates) != 0 {
		t.Fatalf("cancel did not stop discovery: %+v %v", cut, err)
	}
	if scope, err := l.s.discoverAuthorityRepair(t.Context(), "unrelated", bad, 1000); err != nil || scope.records != 0 || len(scope.candidates) != 0 {
		t.Fatalf("discovery crossed its local bucket scope: %+v %v", scope, err)
	}
	stale := got.candidates[0]
	stale.generation++
	if err := l.s.repairScopedAuthorityCandidate(t.Context(), syncClientConfig{Bucket: "b"}, stale, bad, &scopedAuthorityRepair{}); !errors.Is(err, errAuthStale) {
		t.Fatalf("repair accepted a stale authority generation: %v", err)
	}
	df0Log(t, "DF5DISCOVERY", map[string]any{"candidates": len(got.candidates), "roots": got.roots,
		"records": got.records, "edges": got.edges, "components": got.components})
}

type df5ResponseBody struct {
	io.Reader
	io.Closer
}

func TestDF5ScopedStreamRefusesInvalidBody(t *testing.T) {
	g1CDCSpecific(t, "cdcref") // DF39: the fixture builds records or representations whose components are named CDC chunk ids of another object
	raw := gf2TarFixture(t, false)
	base := gf2GzipFixture(t, raw, 1, 65<<10, "basis.tar")
	target := gf2GzipFixture(t, raw, 9, 83<<10, "changed.tar")
	l, _, victims := gf8PrepareSnapshotRepair(t, base, target, repKindDeflateTranslate)
	peer := newAuthLab(t)
	peer.put("target", target)
	_, config := fb16TestServer(t, peer, "df5-stream-scope", false, false)
	config.Key = "target"
	const fetchPath = "/b/target"
	digest := sha256.Sum256(target)
	before := mustLoad(t, l.s, digest)
	removeChunkAnyLayout(t, l.s, victims[1])
	l.offline(func() {})
	bad := map[string]bool{hex.EncodeToString(victims[1][:]): true}
	for _, mode := range []string{"short", "trailing", "wrong-body", "redirect"} {
		t.Run(mode, func(t *testing.T) {
			requestCount := 0
			limited := config
			limited.HTTPClient = &http.Client{Transport: roundTripperFunc(func(req *http.Request) (*http.Response, error) {
				if req.URL.Path == "/outside/no-access" {
					t.Fatal("scoped client followed a redirect outside the named object")
				}
				resp, err := http.DefaultTransport.RoundTrip(req)
				if err != nil || req.URL.Path != fetchPath {
					return resp, err
				}
				requestCount++
				switch mode {
				case "short":
					resp.Body = df5ResponseBody{io.LimitReader(resp.Body, int64(len(target)-1)), resp.Body}
				case "trailing":
					resp.Body = df5ResponseBody{io.MultiReader(resp.Body, bytes.NewReader([]byte{0})), resp.Body}
				case "wrong-body":
					_ = resp.Body.Close()
					body := slices.Clone(target)
					body[0] ^= 1
					resp.Body = io.NopCloser(bytes.NewReader(body))
				case "redirect":
					resp.StatusCode = http.StatusTemporaryRedirect
					resp.Header.Set("Location", config.Endpoint+"/outside/no-access")
				}
				resp.ContentLength = -1
				return resp, nil
			})}
			var result scopedAuthorityRepair
			mustOK(t, l.s.repairScopedAuthority(t.Context(), limited, bad, &result))
			after := mustLoad(t, l.s, digest)
			if requestCount != 1 || result.Streamed != 0 || len(result.Refusals) != 1 || before.Gen != after.Gen || before.Form != after.Form {
				t.Fatalf("unproven stream altered authoritative state: %+v, generations %d and %d", result, before.Gen, after.Gen)
			}
		})
	}
	wrong := config
	wrong.Bucket = "unrelated"
	wrong.HTTPClient = &http.Client{Transport: roundTripperFunc(func(req *http.Request) (*http.Response, error) {
		t.Fatalf("request crossed peer scope: %s", req.URL.Path)
		return nil, context.Canceled
	})}
	var result scopedAuthorityRepair
	mustOK(t, l.s.repairScopedAuthority(t.Context(), wrong, bad, &result))
	if result.Candidates != 0 {
		t.Fatal("foreign bucket supplied a candidate")
	}
	mustOK(t, l.s.repairScopedAuthority(t.Context(), config, bad, &result))
	if result.Streamed != 1 || result.PeerBytes != int64(len(target)) || len(result.Refusals) != 0 {
		t.Fatalf("exact retry did not complete: %+v", result)
	}
	l.offline(func() {})
	l.exact("DF5 exact retry after refused stream")
}

func df5BruteCandidates(s *Store, bucket string, bad map[string]bool) (map[[32]byte]int, error) {
	out := make(map[[32]byte]int)
	return out, s.eachLiveManifest(func(b, _ string) bool { return b == bucket }, func(lm liveMan) error {
		id, err := decodeHexSHA256(lm.man.ObjectSHA256)
		if err != nil {
			return err
		}
		closure, err := s.authClosureOrder(id, nil)
		if errors.Is(err, errAuthMissing) {
			return nil
		}
		if err != nil {
			return err
		}
		match := false
		for _, record := range closure {
			refs, err := s.authRecordChunks(record)
			if err != nil {
				return err
			}
			for _, ref := range refs {
				match = match || bad[ref.SHA256]
			}
		}
		if match {
			out[id]++
		}
		return nil
	})
}

func TestDF5DiscoveryScale(t *testing.T) {
	if os.Getenv("ZEROS3_DF5_SCALE") != "1" {
		t.Skip("set ZEROS3_DF5_SCALE=1 for native metadata scale")
	}
	l := authMigratedLab(t)
	root := mustLoad(t, l.s, sha256.Sum256(l.want["k3"]))
	basis := mustLoad(t, l.s, root.Bases[0].SHA)
	refs, err := l.s.authRecordChunks(basis)
	mustOK(t, err)
	bad := map[string]bool{refs[0].SHA256: true}
	added := 0
	for _, scale := range []int{64, 1024, 8192} {
		for ; added < scale; added++ {
			_, _, err := l.s.CopyObject(CopyObjectRequest{SrcBucket: "b", SrcKey: "k3", DstBucket: "b", DstKey: fmt.Sprintf("alias/%05d", added)})
			mustOK(t, err)
		}
		var oracle map[[32]byte]int
		for round := range 2 {
			order := []string{"brute-closure", "memoized"}
			if round == 1 {
				slices.Reverse(order)
			}
			for _, lane := range order {
				l.offline(func() {})
				runtime.GC()
				var before, after runtime.MemStats
				runtime.ReadMemStats(&before)
				ioBefore := satCounterFile("/proc/self/io")
				cpu, start := fb13CPU(), time.Now()
				var got map[[32]byte]int
				var graph authorityRepairDiscovery
				if lane == "brute-closure" {
					got, err = df5BruteCandidates(l.s, "b", bad)
				} else {
					graph, err = l.s.discoverAuthorityRepair(t.Context(), "b", bad, scopedRepairMaxGraphWork)
					got = make(map[[32]byte]int)
					for _, candidate := range graph.candidates {
						got[candidate.identity]++
					}
				}
				elapsed, usedCPU := time.Since(start), fb13CPU()-cpu
				ioAfter := satCounterFile("/proc/self/io")
				runtime.ReadMemStats(&after)
				mustOK(t, err)
				if oracle != nil && !maps.Equal(oracle, got) {
					t.Fatal("reversed order changed exact root memberships")
				}
				if lane == "brute-closure" {
					oracle = got
				}
				if !maps.Equal(oracle, got) {
					t.Fatal("scale discovery did not reproduce the verified per-root membership")
				}
				total, packs, manifests := fb13Allocation(t, l.dir)
				df0Log(t, "DF5SCALE", map[string]any{
					"aliases": scale, "lane": lane, "round": round, "affected_identities": len(got),
					"wall_ns": elapsed.Nanoseconds(), "cpu_ns": usedCPU.Nanoseconds(),
					"allocated_bytes": after.TotalAlloc - before.TotalAlloc, "heap_end_bytes": after.HeapAlloc,
					"gc_cycles": after.NumGC - before.NumGC, "io": satDiff(ioBefore, ioAfter),
					"roots": graph.roots, "records": graph.records, "edges": graph.edges, "components": graph.components,
					"store_allocation": total, "pack_allocation": packs, "manifest_allocation": manifests,
				})
			}
		}
	}
}

func TestDF5ScopedMultiBaseSnapshot(t *testing.T) {
	g1CDCSpecific(t, "hook") // DF39: the fixture publishes or enumerates its own body records; the hook's record of the same content (or its private base pin) conflicts
	a, b := genRandomBytes(915, 256<<10), genRandomBytes(916, 256<<10)
	target := append(bytes.Clone(a), b...)
	for i := 4095; i < len(target); i += 4096 {
		target[i] ^= 1
	}
	first := append(bytes.Clone(a), genRandomBytes(917, len(b))...)
	second := append(genRandomBytes(918, len(a)), b...)
	l := newAuthLab(t)
	mustOK(t, l.s.ensureFeature(agFeature))
	for _, data := range [][]byte{first, second, target} {
		l.put("target", data)
	}
	l.put("alpha/root", first)
	l.put("beta", second)
	_, err := l.s.AuthorityMigrate(AuthPolicy{Order: "oldest", AllowDelta: true, NoZN7: true, MaxBases: 2, MinSaving: 0.01, Apply: true})
	mustOK(t, err)
	targetID, firstID, secondID := sha256.Sum256(target), sha256.Sum256(first), sha256.Sum256(second)
	original := mustLoad(t, l.s, targetID)
	if len(original.Bases) != 2 {
		t.Fatalf("expected two bases, got %+v", original)
	}
	snapshot := newUUIDv7()
	entries, err := l.s.captureSnapshotEntries("b", "alpha")
	mustOK(t, err)
	if len(entries) != 1 || entries[0].Key != "alpha/root" {
		t.Fatalf("snapshot fixture did not capture the expected base: %+v", entries)
	}
	mustOK(t, l.s.publishSnapshot(snapshotDescriptorV1{SnapshotFormatVersion: snapshotFormatVersion, SnapshotID: snapshot,
		CreatedAt: time.Now().UTC(), SourceBucket: "b", SourcePrefix: "alpha", Entries: entries}))
	for _, k := range []string{"alpha/root", "beta"} {
		mustOK(t, l.s.DeleteObject("b", k))
		delete(l.want, k)
	}
	l.offline(func() {
		_, err := pruneHistoryStore(l.dir, historyPruneOptions{Bucket: "b", KeepLast: pruneKeep(0)}, true)
		mustOK(t, err)
	})
	_, err = l.s.finishAuthorityArchivePlacement(t.Context(), 0, true, 0)
	mustOK(t, err)
	l.verifyOK("DF5 prior to scoped repair of snapshot and hidden bases")

	peer := newAuthLab(t)
	peer.put("alpha/root", first)
	peer.put("target", target)
	_, scope := fb16TestServer(t, peer, "df5-snapshot", false, false)
	for i, base := range [][32]byte{firstID, secondID} {
		r := mustLoad(t, l.s, base)
		c, err := l.s.authRecordChunks(r)
		mustOK(t, err)
		victim, err := decodeHexSHA256(c[0].SHA256)
		mustOK(t, err)
		removeChunkAnyLayout(t, l.s, victim)
		l.offline(func() {})
		if i == 1 {
			_, _, err := l.s.authProve(original, 0)
			mustOK(t, err) // the target does not read this damaged part of its base
		}
		var out scopedAuthorityRepair
		mustOK(t, l.s.repairScopedAuthority(t.Context(), scope, map[string]bool{c[0].SHA256: true}, &out))
		r = mustLoad(t, l.s, targetID)
		if i == 0 && (out.Candidates != 2 || out.Streamed != 1 || r.Gen != original.Gen || len(r.Bases) != 2) {
			t.Fatalf("repair of the snapshot base should preserve both base edges: %+v", out)
		}
		if i == 1 && (out.Candidates != 1 || out.Streamed != 1 || r.Gen != original.Gen+1 || r.Form != authFormPin) {
			t.Fatalf("hidden damaged base should be bypassed through exact root materialization: %+v", out)
		}
		l.offline(func() {})
		l.exact("DF5 surviving current and snapshot roots after recovery")
		l.verifyOK("DF5 recovered sources after restart")
		df0Log(t, "DF5MULTIBASE", map[string]any{"case": i, "target_generation": r.Gen, "form": authFormName(r.Form), "scope": out})
	}
	mustOK(t, l.s.deleteSnapshot(snapshot))
	_, err = l.s.finishAuthorityArchivePlacement(t.Context(), 0, true, 0)
	mustOK(t, err)
	l.verifyOK("DF5 exact root after retiring both previous bases")
}
