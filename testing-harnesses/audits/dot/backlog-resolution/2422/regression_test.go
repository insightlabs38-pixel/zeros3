package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestBacklogSealedRemoteSidecar2422(t *testing.T) {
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
	cred := Credentials{AccessKeyID: "LOCAL2422", SecretAccessKey: "OwnedRemoteSidecarProof"}
	srv := httptest.NewServer(NewServer(remote, cred, "us-east-1"))
	defer srv.Close()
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
				at := (i*2 + j) * 65536
				p := raw[at : at+65536]
				h := sha256.Sum256(p)
				b.Add(h, p)
				recs[h] = p
			}
			p, es, e := b.Finish()
			must(e)
			_, e = s.publishPack(tierCold, p, es)
			must(e)
		}
		must(s.Close())
		must(RemoteInit(root, remoteConfig{Endpoint: srv.URL, Bucket: "remote-packs", Prefix: fmt.Sprintf("sealed-%v", bundle), Region: "us-east-1"}))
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
			t.Fatal("actual native producer", rep)
		}
		if !slices.Contains(s.formatSnapshot().Features, remoteSidecarDigestFeature) {
			t.Fatal("new producer not fenced")
		}
		paths := storeSidecars(root)
		if len(paths) != rep.Packs {
			t.Fatal("actual sidecar count")
		}
		for _, rel := range paths {
			p := filepath.Join(root, rel)
			b, e := os.ReadFile(p)
			must(e)
			c, e := readRemoteSidecar(p)
			must(e)
			if c.Version != remoteSidecarSealedVersion || !isLowerHex(c.Sum, 64) {
				t.Fatal("actual sealed producer")
			}
			x := c
			out, e := sealJSON(&x, &x.Sum)
			must(e)
			if !bytes.Equal(out, b) || x != c {
				t.Fatal("canonical exact")
			}
			bad := c
			bad.ObjectSize++ // remains valid pack extent grammar, digest must detect
			d, e := json.Marshal(bad)
			must(e)
			if _, e = parseRemoteSidecar(d); e == nil || !strings.Contains(e.Error(), "digest mismatch") {
				t.Fatal("syntactically valid change not caught", e)
			}
			if e = mendJudgeAt(root, rel, bytes.NewReader(d), int64(len(d)), 0); e == nil || !strings.Contains(e.Error(), "digest mismatch") {
				t.Fatal("repair validator", e)
			}
			bad = c
			bad.Sum = ""
			d, e = json.Marshal(bad)
			must(e)
			if _, e = parseRemoteSidecar(d); e == nil {
				t.Fatal("missing sealed digest")
			}
			if _, e = parseRemoteSidecar(append(bytes.Clone(b), '\n')); e == nil {
				t.Fatal("noncanonical sealed bytes")
			}
		}
		p := filepath.Join(root, paths[0])
		pp := strings.TrimSuffix(p, remoteSidecarSuffix) + packFileSuffix
		original, e := os.ReadFile(p)
		must(e)
		c, e := readRemoteSidecar(p)
		must(e)
		bad := c
		bad.ObjectSize++
		db, e := json.Marshal(bad)
		must(e)
		must(os.WriteFile(p, db, 0600))
		s.registerRemoteBodies()
		if remoteBodyAt(pp) != nil {
			t.Fatal("registration did not drop damaged receipt")
		}
		must(os.WriteFile(p, original, 0600))
		s.registerRemoteBodies()
		if remoteBodyAt(pp) == nil {
			t.Fatal("restored valid registration")
		}
		// Earlier version1 grammar remains valid alongside newly fenced v2.
		legacy := c
		legacy.Version = remoteSidecarVersion
		legacy.Sum = ""
		lb, e := json.Marshal(legacy)
		must(e)
		must(os.WriteFile(p, lb, 0600))
		must(s.Close())
		s, e = OpenStore(root)
		must(e)
		for h, want := range recs {
			got, e := s.casRead(h)
			must(e)
			if !bytes.Equal(got, want) {
				t.Fatal("exact mixed-version native reads")
			}
		}
		must(os.WriteFile(p, original, 0600))
		s.registerRemoteBodies()
		must(s.Close())
		s, e = OpenStore(root)
		must(e)
		for h, want := range recs {
			got, e := s.casRead(h)
			must(e)
			if !bytes.Equal(got, want) {
				t.Fatal("exact sealed native reads")
			}
		}
		must(s.Close())
		t.Logf("bundle=%v actual_sealed_packs=%d objects=%d valid_shape_damage_refused=true registration_refused=true legacy_mixed_exact=%d native_records=%d", bundle, rep.Packs, rep.Objects, len(recs), len(recs))
	}
}
