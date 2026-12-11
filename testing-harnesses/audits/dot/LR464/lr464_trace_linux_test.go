package main

import (
	"archive/tar"
	"bytes"
	"cmp"
	"compress/gzip"
	"crypto/sha256"
	"fmt"
	"io"
	"math"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

type lr464Row struct {
	sum         [32]byte
	body        []byte
	birth, dead int
}
type lr464Pack struct {
	rows []*lr464Row
	size int64
}

func lr464Archive(t *testing.T, p string) map[string][]byte {
	f, e := os.Open(p)
	mustOK(t, e)
	defer f.Close()
	z, e := gzip.NewReader(f)
	mustOK(t, e)
	defer z.Close()
	r := tar.NewReader(z)
	out := map[string][]byte{}
	for {
		h, e := r.Next()
		if e == io.EOF {
			break
		}
		mustOK(t, e)
		_, name, ok := strings.Cut(h.Name, "/")
		if !ok || h.Typeflag != tar.TypeReg || h.Size < 1 || h.Size > 1<<20 || path.Clean(name) != name {
			continue
		}
		if !strings.HasPrefix(name, "src/") && !strings.HasPrefix(name, "lib/") && !strings.HasPrefix(name, "include/") {
			continue
		}
		if out[name] != nil {
			t.Fatalf("duplicated source path %s", name)
		}
		out[name], e = io.ReadAll(r)
		mustOK(t, e)
	}
	return out
}
func lr464PricePacks(rows []*lr464Row, g func(*lr464Row) int) []lr464Pack {
	const target = 512 << 10
	var out []lr464Pack
	var p lr464Pack
	var tag int
	for _, r := range rows {
		tc := int64(len(r.body)) + packRecHdr(!packWriteV1()) + packIndexEntrySize
		if len(p.rows) > 0 && (p.size+tc > target || g(r) != tag) {
			out = append(out, p)
			p = lr464Pack{}
		}
		if len(p.rows) == 0 {
			p.size = packFixedBytes
			tag = g(r)
		}
		p.rows = append(p.rows, r)
		p.size += tc
	}
	if len(p.rows) > 0 {
		out = append(out, p)
	}
	return out
}
func lr464Accounting(t *testing.T, label string, packs []lr464Pack, stage int, proof []packUsage) {
	var total, deads, discard4, discard16 int64
	type eligible struct {
		id          int
		save, carry int64
	}
	var opts []eligible
	for i, p := range packs {
		total += p.size
		nlive := 0
		var carry, off int64
		off = packHeaderSize
		for _, r := range p.rows {
			n := int64(len(r.body))
			lo, hi := off+packRecHdr(!packWriteV1()), off+packRecHdr(!packWriteV1())+n
			if r.dead <= stage {
				deads += n
				discard4 += max(0, hi/4096*4096-(lo+4095)/4096*4096)
				discard16 += max(0, hi/16384*16384-(lo+16383)/16384*16384)
			} else {
				nlive++
				carry += n + packRecHdr(!packWriteV1()) + packIndexEntrySize
			}
			off = hi
		}
		if nlive != 0 {
			carry += packFixedBytes
		}
		eligibleHere := nlive == 0 || (nlive < len(p.rows) && carry*100 < 50*p.size)
		if proof != nil {
			u := proof[i]
			if u.Size != p.size || u.LiveRecords != nlive || u.Records != len(p.rows) || u.livePhysical() != carry ||
				eligibleHere != (len(selectRepackPacks([]packUsage{u}, 50, false)) > 0) {
				t.Fatalf("native census mismatch pack %d %+v expected size %d live count %d carry %d", i, u, p.size, nlive, carry)
			}
		}
		if eligibleHere {
			opts = append(opts, eligible{i, p.size - carry, carry})
		}
	}
	slices.SortStableFunc(opts, func(a, b eligible) int { return cmp.Compare(b.save, a.save) })
	var save, carry, save8, carry8 int64
	for i, e := range opts {
		save += e.save
		carry += e.carry
		if i < 8 {
			save8 += e.save
			carry8 += e.carry
		}
	}
	t.Logf("LR464 order=%s stage=%d packs=%d ingest=%d dead=%d payload4=%d payload16=%d eligible=%d reclaim=%d carry=%d reclaim8=%d carry8=%d", label, stage, len(packs), total, deads, discard4, discard16, len(opts), save, carry, save8, carry8)
}
func TestLR464RealRetentionGeometry(t *testing.T) {
	d := os.Getenv("LR464_CORPUS")
	if d == "" {
		t.Skip("provide frozen publisher archives")
	}
	g1CDCSpecific(t, "cdcbaseline")
	// Hold the ingest policy fixed: this study owns only the deliberately
	// packed layout below, not a mixed direct-ingest/second-copy population.
	prior := directPackMinBytes
	directPackMinBytes = math.MaxInt64
	t.Cleanup(func() { directPackMinBytes = prior })

	for _, family := range []struct {
		name string
		vers []string
	}{
		{"curl", []string{"8.20.0", "8.21.0", "8.22.0", "8.23.0"}},
		{"nginx", []string{"1.26.0", "1.26.1", "1.26.2", "1.26.3"}},
		{"jq", []string{"1.7.1", "1.8.0", "1.8.1", "1.8.2"}},
	} {
		t.Run(family.name, func(t *testing.T) {
			s, _ := df49LooseStore(t)
			defer s.Close()
			var revs []map[string][]byte
			for _, v := range family.vers {
				revs = append(revs, lr464Archive(t, filepath.Join(d, family.name+"-"+v+".tar.gz")))
			}
			var names []string
			for f := range revs[0] {
				if revs[1][f] != nil && revs[2][f] != nil && revs[3][f] != nil {
					names = append(names, f)
				}
			}
			slices.Sort(names)
			if len(names) < 20 {
				t.Fatal("source corpus unexpectedly empty")
			}
			seen := map[[32]byte]*lr464Row{}
			var rows []*lr464Row
			const snap = "0190a000-0000-7000-8000-000000000297"
			updates := 0
			for i, rev := range revs {
				for _, f := range names {
					v := rev[f]
					if i > 0 && bytes.Equal(v, revs[i-1][f]) {
						continue
					}
					_, e := s.PutObject("b", f, v, "application/octet-stream", nil)
					mustOK(t, e)
					updates++
					c := newCDCChunker(bytes.NewReader(v))
					for {
						p, e := c.nextView()
						if e == io.EOF {
							break
						}
						mustOK(t, e)
						h := sha256.Sum256(p)
						if seen[h] == nil {
							r := &lr464Row{h, bytes.Clone(p), i, 4}
							rows = append(rows, r)
							seen[h] = r
						}
					}
					c.release()
				}
				if i == 0 {
					entries, e := s.captureSnapshotEntries("b", "")
					mustOK(t, e)
					if len(entries) != len(names) {
						t.Fatalf("snapshot captured %d of %d files", len(entries), len(names))
					}
					mustOK(t, s.publishSnapshot(snapshotDescriptorV1{SnapshotFormatVersion: snapshotFormatVersion, SnapshotID: snap, CreatedAt: time.Unix(1810000000, 0).UTC(), SourceBucket: "b", Entries: entries}))
				}
			}
			if st := s.packSnap(); st != nil && len(st.packs) != 0 {
				t.Fatal("fixture direct ingestion unexpectedly created a competing primary")
			}
			baseline := lr464PricePacks(rows, func(*lr464Row) int { return 0 })
			var ids []packInfo
			var initialSHA [][32]byte
			for _, p := range baseline {
				var parts [][]byte
				for _, r := range p.rows {
					parts = append(parts, r.body)
				}
				x, actual := fb07AddRawPack(t, s, parts...)
				exact := slices.Clone(actual)
				slices.SortFunc(exact, func(a, b packEntry) int { return cmp.Compare(a.off, b.off) })
				off := uint64(packHeaderSize)
				if len(exact) != len(p.rows) {
					t.Fatal("wrong number of raw packed records")
				}
				for i, r := range p.rows {
					off += uint64(packRecHdr(!packWriteV1()))
					a := exact[i]
					if a.off != off || int(a.stored) != len(r.body) || a.sha != r.sum || a.codec != packCodecRaw {
						t.Fatal(fmt.Sprintf("raw pack row %d extent differs from budget model", i))
					}
					off += uint64(a.stored)
				}
				ids = append(ids, x)
				raw, e := os.ReadFile(x.path)
				mustOK(t, e)
				initialSHA = append(initialSHA, sha256.Sum256(raw))
			}
			var proof [4][]packUsage
			for stage := range 4 {
				if stage == 1 || stage == 2 {
					keep := 3 - stage
					p, e := s.PlanHistoryPrune(historyPruneOptions{Bucket: "b", KeepLast: &keep})
					mustOK(t, e)
					mustOK(t, s.ApplyHistoryPrune(&p))
				}
				if stage == 3 {
					mustOK(t, s.deleteSnapshot(snap))
				}
				rr, e := s.computeReachability(true)
				mustOK(t, e)
				if !rr.OK() {
					t.Fatal("corpus is not independently green")
				}
				l := rr.liveSet()
				for _, r := range rows {
					live := l.has(r.sum)
					if !live && r.dead == 4 {
						r.dead = stage
					}
					if live && r.dead < stage {
						t.Fatal("deletion schedule unexpectedly resurrected a mark")
					}
					if stage == 0 && !live {
						t.Fatal("real archive member is not named by baseline mark")
					}
				}
				byID := map[string]packUsage{}
				for _, u := range s.packUsagesLive(l) {
					byID[u.ID] = u
				}
				for _, p := range ids {
					u, ok := byID[p.id]
					if !ok {
						t.Fatal("native packed record missing")
					}
					proof[stage] = append(proof[stage], u)
				}
			}
			for i, p := range ids {
				raw, e := os.ReadFile(p.path)
				mustOK(t, e)
				if sha256.Sum256(raw) != initialSHA[i] {
					t.Fatal("analysis changed a sealed pack")
				}
			}
			oracleRows := slices.Clone(rows)
			slices.SortStableFunc(oracleRows, func(a, b *lr464Row) int { return cmp.Compare(a.dead, b.dead) })
			age := lr464PricePacks(rows, func(r *lr464Row) int { return r.birth })
			oracle := lr464PricePacks(oracleRows, func(r *lr464Row) int { return r.dead })
			t.Logf("LR464F family=%s files=%d updates=%d chunks=%d record=%d", family.name, len(names), updates, len(rows), packRecHdr(!packWriteV1())+packIndexEntrySize)
			traceDir := os.Getenv("LR464_TRACE")
			if traceDir == "" {
				t.Fatal("set LR464_TRACE to a scratch directory")
			}
			trace, err := os.Create(filepath.Join(traceDir, family.name+".tsv"))
			mustOK(t, err)
			for _, r := range rows {
				_, err = fmt.Fprintf(trace, "%x\t%d\t%d\t%d\n", r.sum, len(r.body), r.birth, r.dead)
				mustOK(t, err)
			}
			mustOK(t, trace.Close())
			for stage := range 4 {
				lr464Accounting(t, "arrival", baseline, stage, proof[stage])
				lr464Accounting(t, "birth", age, stage, nil)
				lr464Accounting(t, "oracle", oracle, stage, nil)
			}
		})
	}
}
