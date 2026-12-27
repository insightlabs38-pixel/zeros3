package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestBacklogRemoteSideDigest2407(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	raw, e := os.ReadFile("/tmp/zs-base235/zeros3.go")
	must(e)
	if fmt.Sprintf("%x", sha256.Sum256(raw)) != "f590bad07f2f365197b3f6417bfb6ac20ada41cc40add27de6f8da1842484f69" {
		t.Fatal("owner")
	}
	remote, e := OpenStore(t.TempDir())
	must(e)
	defer remote.Close()
	must(remote.CreateBucket("remote-packs"))
	cred := Credentials{AccessKeyID: "LOCAL2407", SecretAccessKey: "OwnedLocalRemoteDigest"}
	sv := httptest.NewServer(NewServer(remote, cred, "us-east-1"))
	defer sv.Close()
	t.Setenv("ZEROS3_REMOTE_DISK_CACHE_MIB", "0")
	t.Setenv("ZEROS3_REMOTE_ACCESS_KEY_ID", cred.AccessKeyID)
	t.Setenv("ZEROS3_REMOTE_SECRET_ACCESS_KEY", cred.SecretAccessKey)
	for _, bundle := range []bool{false, true} {
		root := t.TempDir()
		s, e := OpenStore(root)
		must(e)
		recs := map[[32]byte][]byte{}
		for i := range 8 {
			b, e := s.newPackBuilder(tierCold, nil, 2)
			must(e)
			for j := range 2 {
				at := (2*i + j) * 65536
				p := raw[at : at+65536]
				h := sha256.Sum256(p)
				b.Add(h, p)
				recs[h] = p
			}
			path, es, e := b.Finish()
			must(e)
			_, e = s.publishPack(tierCold, path, es)
			must(e)
		}
		must(s.Close())
		must(RemoteInit(root, remoteConfig{Endpoint: sv.URL, Bucket: "remote-packs", Prefix: fmt.Sprintf("digest-%v", bundle), Region: "us-east-1"}))
		s, e = OpenStore(root)
		must(e)
		opt := DefaultRemoteOffloadOptions()
		opt.Apply = true
		if bundle {
			opt.BundleBelow = 1 << 20
			opt.BundleTarget = 512 << 10
		} else {
			opt.BundleBelow = 0
		}
		rep, e := s.remoteOffload(opt)
		must(e)
		if rep.Packs < 8 || bundle != (rep.Bundles > 0) {
			t.Fatal("actual producer mode", bundle, rep)
		}
		sides := storeSidecars(root)
		if len(sides) != rep.Packs {
			t.Fatal("sidecar count")
		}
		rs, e := remoteStoreFor(root)
		must(e)
		seen := map[string]string{}
		bad := 0
		legacy := 0
		for _, rel := range sides {
			path := filepath.Join(root, rel)
			sc, e := readRemoteSidecar(path)
			must(e)
			must(sc.stockValidate2407())
			must(sc.validate())
			if _, ok := seen[sc.Key]; !ok {
				var buf bytes.Buffer
				must(rs.stream(context.Background(), sc.Key, sc.ObjectSize, func() io.Writer { buf.Reset(); return &buf }))
				if int64(buf.Len()) != sc.ObjectSize || fmt.Sprintf("%x", sha256.Sum256(buf.Bytes())) != sc.ObjectSHA256 {
					t.Fatal("exact signed producer object")
				}
				seen[sc.Key] = sc.ObjectSHA256
			} else if seen[sc.Key] != sc.ObjectSHA256 {
				t.Fatal("actual shared digest")
			}
			if strings.HasPrefix(sc.Key, "bundles/") && sc.Key != "bundles/"+sc.ObjectSHA256+remoteBundleSuffix {
				t.Fatal("native producer bundle identity")
			}
			// Same version1 fields present before read-index generation, derived only
			// from this independently read and verified actual producer receipt.
			old := sc
			old.ReadIndexBytes = 0
			old.ReadIndexSHA256 = ""
			data, e := json.Marshal(old)
			must(e)
			oFile := filepath.Join(t.TempDir(), filepath.Base(path))
			must(os.WriteFile(oFile, data, 0600))
			prior, e := readRemoteSidecar(oFile)
			must(e)
			if prior != old {
				t.Fatal("prior grammar roundtrip")
			}
			legacy++
			for _, digest := range []string{"", sc.ObjectSHA256[:63], strings.Repeat("G", 64), strings.ToUpper(sc.ObjectSHA256)} {
				if digest == sc.ObjectSHA256 {
					continue
				}
				broken := sc
				broken.ObjectSHA256 = digest
				must(broken.stockValidate2407())
				if broken.validate() == nil {
					t.Fatal("bad digest accepted")
				}
				d, e := json.Marshal(broken)
				must(e)
				if e = mendJudgeAt(root, rel, bytes.NewReader(d), int64(len(d)), 0); e == nil || !strings.Contains(e.Error(), "object digest") {
					t.Fatal("malformed receipt judged sound")
				}
				bad++
			}
			if strings.HasPrefix(sc.Key, "bundles/") {
				broken := sc
				broken.ObjectSHA256 = strings.Repeat("0", 64)
				if broken.ObjectSHA256 == sc.ObjectSHA256 {
					broken.ObjectSHA256 = strings.Repeat("1", 64)
				}
				must(broken.stockValidate2407())
				if broken.validate() == nil {
					t.Fatal("mismatched bundle digest")
				}
				bad++
			}
		}
		for h, want := range recs {
			got, e := s.casRead(h)
			must(e)
			if !bytes.Equal(got, want) {
				t.Fatal("exact native record data")
			}
		}
		must(s.Close())
		s, e = OpenStore(root)
		must(e)
		for h, want := range recs {
			got, e := s.casRead(h)
			must(e)
			if !bytes.Equal(got, want) {
				t.Fatal("exact reopen native data")
			}
		}
		must(s.Close())
		t.Logf("bundle=%v packs=%d bundles=%d verified_objects=%d exact_record_reads=%d prior_schema=%d invalid_digest_controls=%d", bundle, rep.Packs, rep.Bundles, len(seen), len(recs)*2, legacy, bad)
	}
}
