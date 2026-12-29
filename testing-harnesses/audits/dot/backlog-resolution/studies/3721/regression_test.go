package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
"encoding/hex"
"fmt"
	"os"
	"path/filepath"
	"testing"
)

func TestBacklogNativeNixTransport3721(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	var panel struct {
		Rows []struct {
			Codec   string
			Objects []struct {
				Raw string `json:"raw_narinfo"`
			}
		}
	}
	b, e := os.ReadFile("/tmp/zs-resume/studies/3550/out/result.json")
	must(e)
	must(json.Unmarshal(b, &panel))
	base := "/workspace/scratch/59970b1bf780/zs-nar3543"
	s, e := OpenStore(t.TempDir())
	must(e)
	defer s.Close()
	g := VolumeGeometry{volDefaultBlock, volDefaultFanout}
	ctx := context.Background()
	count, unsupported := 0, 0
	for _, q := range panel.Rows {
		for _, x := range q.Objects {
			n, e := ParseNixNarInfo([]byte(x.Raw))
			must(e)
			p := filepath.Join(base, "binary-"+q.Codec+"-a", n.URL)
			wire, e := os.ReadFile(p)
			must(e)
			outer := append([]byte("selected-prefix"), wire...)
			outer = append(outer, []byte("selected-suffix")...)
			src, e := s.VolumeImport(bytes.NewReader(outer), int64(len(outer)), g)
			must(e)
			before, e := s.Volumes()
			must(e)
			call := func(z NixNarInfo, source *VolumeRoot, off, length int64) (NixTransportImportResult, error) {
				return s.VolumeImportNixTransport(ctx, source.Volume, source.Gen, off, length, z, g)
			}
			if q.Codec == "zstd" {
				if _, e := call(n, src, 15, int64(len(wire))); e == nil {
					t.Fatal("unqualified codec accepted", q.Codec)
				}
				after, e := s.Volumes()
				must(e)
				if len(after) != len(before) {
					t.Fatal("unsupported codec published")
				}
				unsupported++
				continue
			}
			if q.Codec == "gzip" || q.Codec == "xz" {
                badWire:=n;badWire.FileHash[0]^=1
                if _,e:=call(badWire,src,15,int64(len(wire)));e==nil{t.Fatal("wrong wire digest accepted")}
                canceled,stop:=context.WithCancel(ctx);stop()
                if _,e:=s.VolumeImportNixTransport(canceled,src.Volume,src.Gen,15,int64(len(wire)),n,g);e!=context.Canceled{t.Fatal("cancellation",e)}
                afterWire,wireErr:=s.Volumes();must(wireErr);if len(afterWire)!=len(before){t.Fatal("wire/cancellation published")}
				bad := n
				bad.NarHash[0] ^= 1
				if _, e := call(bad, src, 15, int64(len(wire))); e == nil {
					t.Fatal("wrong NAR digest accepted")
				}
				after, e := s.Volumes()
				must(e)
				if len(after) != len(before) {
					t.Fatal("wrong NAR digest published")
				}
				bad = n
				bad.NarSize--
				if _, e := call(bad, src, 15, int64(len(wire))); e == nil {
					t.Fatal("short declared NAR accepted")
				}
				after, e = s.Volumes()
				must(e)
				if len(after) != len(before) {
					t.Fatal("wrong NAR size published")
				}
				junk := append(bytes.Clone(wire), 0x7e)
				j, e := s.VolumeImport(bytes.NewReader(junk), int64(len(junk)), g)
				must(e)
				bad = n
				bad.FileSize = int64(len(junk))
				bad.FileHash = sha256.Sum256(junk)
				before2, e := s.Volumes()
				must(e)
				if _, e := call(bad, j, 0, int64(len(junk))); e == nil {
					t.Fatal("compressed trailing byte accepted")
				}
				after, e = s.Volumes()
				must(e)
				if len(after) != len(before2) {
					t.Fatal("trailing compressed data published")
				}
			}
			out, e := call(n, src, 15, int64(len(wire)))
			must(e)
			if out.WireSHA256 != n.FileHash || out.NARSHA256 != n.NarHash || out.NARBytes != n.NarSize || out.WireBytes != n.FileSize || out.Generation != 1 {
				t.Fatal("transport receipt", out)
			}
			must(s.VolumeDelete(src.Volume))
			r, e := s.VolumeOpenReader(out.Volume, out.Generation)
			must(e)
			must(n.VerifyNAR(ctx, r, r.Size()))
			must(r.Close())
			count++
			t.Logf("actual %s transport=%d NAR=%d named=%d copied=%d zero-skipped=%d exact after source retirement", q.Codec, out.WireBytes, out.NARBytes, out.NamedBytes, out.CopiedBytes, out.ZeroBytes)
		}
	}
	if count != 8 || unsupported != 2 {
		t.Fatal(count, unsupported)
	}


        type row struct {Name,Path string; Wire,Raw int64; WireSHA string `json:"wire_sha"`; RawSHA string `json:"raw_sha"`}
        var rows []row
        extra,e:=os.ReadFile("/tmp/zs-resume/studies/3559/out/result.json");must(e);must(json.Unmarshal(extra,&rows))
        large:=0
        for _,x:=range rows{
            if x.Name!="holdout-1block"&&x.Name!="holdout-4MiB"{continue}
            wire,e:=os.ReadFile(x.Path);must(e)
            expected,e:=hex.DecodeString(x.RawSHA);must(e);if len(expected)!=32{t.Fatal("expected SHA")}
            var nh [32]byte;copy(nh[:],expected)
            n:=NixNarInfo{Compression:"xz",FileSize:int64(len(wire)),NarSize:x.Raw,FileHash:sha256.Sum256(wire),NarHash:nh}
            if fmt.Sprintf("%x",n.FileHash)!=x.WireSHA||n.FileSize!=x.Wire{t.Fatal("wire hash")}
            src,e:=s.VolumeImport(bytes.NewReader(wire),int64(len(wire)),g);must(e)
            out,e:=s.VolumeImportNixTransport(ctx,src.Volume,src.Gen,0,int64(len(wire)),n,g);must(e)
            if out.CopiedBytes+out.ZeroBytes!=n.NarSize||out.ZeroBytes<60<<20{t.Fatal("actual sparse holdout",out)}
            must(s.VolumeDelete(src.Volume));r,e:=s.VolumeOpenReader(out.Volume,out.Generation);must(e);must(n.VerifyNAR(ctx,r,r.Size()));must(r.Close())
            large++
            t.Logf("actual xz %s wire=%d logical=%d copied=%d zero=%d exact after source retirement",x.Name,out.WireBytes,out.NARBytes,out.CopiedBytes,out.ZeroBytes)
        }

        if large!=2{t.Fatal("missing checked XZ holdout",large)}
	z, e := s.Verify(true)
	must(e)
	if !z.OK() {
		t.Fatal(z.Issues)
	}
}
