package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestBacklogLocatorCoverage592(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_251_ROOT")
	for _, f := range []struct{ name, path string }{{"Go", "wholetrace47/corpus/acf2bf82de896654b4f975ba9620f85de9106e7e.go.txt"}, {"ELF", "elf116-corpus/rg-15.1.0.elf"}, {"CLDR", "ingest84/corpus/real-cldr-crd-concat"}} {
		raw, e := os.ReadFile(filepath.Join(root, f.path))
		if e != nil {
			t.Fatal(e)
		}
		for _, arm := range []struct {
			name     string
			coded    bool
			blockLog uint8
		}{{"raw", false, 0}, {"independent-block16KiB", true, 14}, {"native-reference-auto", true, 0}} {
			t.Run(f.name+"/"+arm.name, func(t *testing.T) {
				dir := t.TempDir()
				s, e := OpenStore(dir)
				if e != nil {
					t.Fatal(e)
				}
				defer func() { s.Close() }()
				if e = s.CreateBucket("b"); e != nil {
					t.Fatal(e)
				}
				var bodies [][]byte
				chunks := map[[32]byte]int64{}
				for i := 0; i < 128; i++ {
					off := i * 7919 % (len(raw) - 16384)
					b := raw[off : off+16384]
					key := fmt.Sprintf("r/%05d", i)
					done := s.beginOp()
					ing, e := s.ingestStream(bytes.NewReader(b), true, ingestOptions{size: 16384, overlapFlush: true})
					if e == nil {
						_, e = s.commitIngested("b", key, ing, "application/octet-stream", nil, putCondition{})
					}
					done()
					if e != nil {
						t.Fatal(e)
					}
					ent, e := s.lookupObject("b", key)
					if e != nil {
						t.Fatal(e)
					}
					man, e := s.readVerifiedManifest(ent.manifestUUID, ent.manifestSHA256)
					if e != nil {
						t.Fatal(e)
					}
					ps, e := chunkPieces(man)
					if e != nil {
						t.Fatal(e)
					}
					for _, p := range ps {
						chunks[p.SHA] = p.Len
					}
					bodies = append(bodies, b)
				}
				var batch []compactCandidate
				for sha, n := range chunks {
					batch = append(batch, compactCandidate{sum: sha, size: n})
				}
				slices.SortFunc(batch, func(a, b compactCandidate) int { return bytes.Compare(a.sum[:], b.sum[:]) })
				var comp *packCompressor
				if arm.coded {
					comp = newBlockCompressor(true, arm.blockLog)
				}
				path, entries, e := s.stagePack(tierHot, batch, s.casRead, func(_ compactCandidate, e error) error { return e }, comp)
				if e != nil {
					t.Fatal(e)
				}
				pi, e := s.publishPack(tierHot, path, entries)
				if e != nil {
					t.Fatal("actual verified native pack", e)
				}
				codes := map[byte]int{}
				for _, v := range entries {
					codes[v.codec]++
				}
				if e = s.Close(); e != nil {
					t.Fatal(e)
				}
				s, e = OpenStore(dir)
				if e != nil {
					t.Fatal(e)
				}
				// Compare ordinary healthy live logical locator records to the independently verified
				// actual staged inventory. Do not construct or repair any index.
				st:=s.packSnap()
				dataTotal,dataExact,internalTotal,internalExact:=0,0,0,0
				for _,want:=range entries{
					exact:=false
					for _,loc:=range st.appendLocs(nil,want.sha){
						if int(loc.pack)<0||int(loc.pack)>=len(st.packs){t.Fatal("ordinary current locator range")}
						if st.packs[loc.pack].id==pi.id&&st.locEntry(want.sha,loc)==want{exact=true;break}
					}
					if _,isData:=chunks[want.sha];isData{dataTotal++;if exact{dataExact++}}else{internalTotal++;if exact{internalExact++}}
				}
				t.Logf("family=%s arm=%s indexed_data_exact=%d/%d internal_inventory_exact=%d/%d pack_bytes=%d records=%d",f.name,arm.name,dataExact,dataTotal,internalExact,internalTotal,pi.size,len(entries))
				if dataExact!=dataTotal{t.Fatal("healthy ordinary data locator mismatch")}
				for i,b:=range bodies{ent,m,e:=s.headServed("b",fmt.Sprintf("r/%05d",i));if e!=nil||ent.size!=int64(len(b)){t.Fatal("native original head",e)};got,e:=s.readServedRange(m,0,ent.size);if e!=nil||!bytes.Equal(got,b){t.Fatal("ordinary native original bytes",e)};if sha256.Sum256(got)!=sha256.Sum256(b){t.Fatal("whole digest")}}
				v,e:=s.Verify(true);if e!=nil||!v.OK(){t.Fatal("normal healthy deep verify",e,v.Issues)}
			})
		}
	}
}
