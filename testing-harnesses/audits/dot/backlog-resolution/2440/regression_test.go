package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestBacklogNativeSingleSidecarRepair2440(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	raw, e := os.ReadFile("/tmp/zs-base235/zeros3.go")
	must(e)
	elf, e := os.ReadFile("/workspace/scratch/59970b1bf780/zs-dot.xdz0Ui/toolchain/go/bin/go")
	must(e)
	if fmt.Sprintf("%x", sha256.Sum256(raw)) != "f590bad07f2f365197b3f6417bfb6ac20ada41cc40add27de6f8da1842484f69" || fmt.Sprintf("%x", sha256.Sum256(elf)) != "1db869c560a193573a71be466a34e0d4abb7792d78165c6102cdda069276a3a8" {
		t.Fatal("owner inputs")
	}
	remote, e := OpenStore(t.TempDir())
	must(e)
	defer remote.Close()
	must(remote.CreateBucket("remote-packs"))
	cred := Credentials{AccessKeyID: "LOCAL2419", SecretAccessKey: "OwnedRemoteBodyReference"}
	srv := httptest.NewServer(NewServer(remote, cred, "us-east-1"))
	defer srv.Close()
	t.Setenv("ZEROS3_REMOTE_DISK_CACHE_MIB", "0")
	t.Setenv("ZEROS3_REMOTE_ACCESS_KEY_ID", cred.AccessKeyID)
	t.Setenv("ZEROS3_REMOTE_SECRET_ACCESS_KEY", cred.SecretAccessKey)
	for _, mode := range []string{"indexed", "legacy", "bundle"} {
		bundled := mode == "bundle"
		oldBuild := remoteReadIndexBuild
		remoteReadIndexBuild = mode != "legacy"
		t.Cleanup(func() { remoteReadIndexBuild = oldBuild })
		root := t.TempDir()
		s, e := OpenStore(root)
		must(e)
		recs := map[[32]byte][]byte{}
		packs := 2
		if bundled {
			packs = 8
		}
		for i := range packs {
			b, e := s.newPackBuilderAs(tierCold, nil, 2, i%2 == 0)
			must(e)
			for j := range 2 {
				src := raw
				if (i+j)%2 != 0 {
					src = elf
				}
				at := (i*181937 + j*7919) % (len(src) - 65536)
				p := src[at : at+65536]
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
		must(RemoteInit(root, remoteConfig{Endpoint: srv.URL, Bucket: "remote-packs", Prefix: "recover-" + mode, Region: "us-east-1"}))
		s, e = OpenStore(root)
		must(e)
		opt := DefaultRemoteOffloadOptions()
		opt.Apply = true
		if bundled {
			opt.BundleBelow = 1 << 20
			opt.BundleTarget = 512 << 10
		} else {
			opt.BundleBelow = 0
		}
		st, e := s.remoteOffload(opt)
		must(e)
		if st.Packs < packs || bundled != (st.Bundles > 0) {
			t.Fatal("actual native object layout", st)
		}
		must(s.Close())
		paths := storeSidecars(root)
		var recovered int
		var fetched int64
		for _, rel := range paths {
			sidePath := filepath.Join(root, rel)
			original, e := os.ReadFile(sidePath)
			must(e)
			expected, e := readRemoteSidecar(sidePath)
			must(e)
			if bundled && !strings.HasPrefix(expected.Key, "bundles/") {
				continue
			}
			pp := strings.TrimSuffix(sidePath, remoteSidecarSuffix) + packFileSuffix
			f, e := os.Open(pp)
			must(e)
			fi, e := f.Stat()
			must(e)
			var stubHdr [packHeaderSize]byte
			_, e = f.ReadAt(stubHdr[:], 0)
			must(e)
			hdr, e := stubPackHeader(stubHdr[:])
			must(e)
			local, e := readPackIndexIdentity(stubHeaderReader{r: f, hdr: hdr}, fi.Size())
			must(e)
			id := strings.TrimSuffix(filepath.Base(pp), packFileSuffix)
			if id != fmt.Sprintf("%x", local.bodySHA) {
				t.Fatal("stub pack identity")
			}
			// The original sidecar is removed from the owned scratch store. Its
			// bytes remain solely for post-reconstruction independent comparison.
			must(os.Remove(sidePath))
			candidate, e := remoteRepairSingleSidecar(context.Background(), root, id, false)
			if bundled {
				if !errors.Is(e, errRemoteMissing) {
					t.Fatal("bundle-only must refuse deterministic single object", e)
				}
				if _, e = os.Stat(sidePath); !os.IsNotExist(e) {
					t.Fatal("unexpected sidecar")
				}
				must(os.WriteFile(sidePath, original, 0600))
				must(f.Close())
				continue
			}
			must(e)
			if candidate != expected {
				t.Fatal("dry-run exact original native sidecar", candidate, expected)
			}
			if _, e = os.Stat(sidePath); !os.IsNotExist(e) {
				t.Fatal("dry-run wrote sidecar")
			}
			// Unknown id and malformed id must not create metadata.
			if _, e = remoteRepairSingleSidecar(context.Background(), root, strings.Repeat("0", 64), true); e == nil {
				t.Fatal("missing stub accepted")
			}
			if _, e = remoteRepairSingleSidecar(context.Background(), root, "not-a-pack", true); e == nil {
				t.Fatal("invalid id accepted")
			}
			// One changed sparse byte, restored for actual repair.
			mut, e := os.OpenFile(pp, os.O_RDWR, 0600)
			must(e)
			at := int64(candidate.IndexOffset) - 1
			var saved [1]byte
			_, e = mut.ReadAt(saved[:], at)
			must(e)
			_, e = mut.WriteAt([]byte{saved[0] ^ 1}, at)
			must(e)
			must(mut.Close())
			if _, e = remoteRepairSingleSidecar(context.Background(), root, id, true); e == nil {
				t.Fatal("changed stub accepted")
			}
			mut, e = os.OpenFile(pp, os.O_RDWR, 0600)
			must(e)
			_, e = mut.WriteAt(saved[:], at)
			must(e)
			must(mut.Close())
			candidate, e = remoteRepairSingleSidecar(context.Background(), root, id, true)
			must(e)
			data, e := os.ReadFile(sidePath)
			must(e)
			if candidate != expected || !bytes.Equal(data, original) {
				t.Fatal("exact applied native original sidecar")
			}
			if _, e = remoteRepairSingleSidecar(context.Background(), root, id, true); e == nil {
				t.Fatal("overwrite accepted")
			}
			after, e := os.ReadFile(sidePath)
			must(e)
			if !bytes.Equal(after, data) {
				t.Fatal("sidecar overwritten")
			}
			must(f.Close())
			fetched += candidate.Size
			recovered++
			t.Logf("mode=%s native rooted=%v object_bytes=%d sidecar=%d read_index=%d", mode, local.rooted, candidate.Size, len(data), candidate.ReadIndexBytes)
		}
		s, e = OpenStore(root)
		must(e)
		for h, p := range recs {
			v, e := s.casRead(h)
			must(e)
			if !bytes.Equal(v, p) {
				t.Fatal("native reopened remote data")
			}
		}
		must(s.Close())
		remoteReadIndexBuild = oldBuild
		if !bundled && recovered != packs || bundled && recovered != 0 {
			t.Fatal("exact bounded recovery result", bundled, recovered)
		}
		t.Logf("bundle=%v actual_packs=%d repaired_single_sidecars=%d signed_full_object_bytes=%d native_reopened_records=%d", bundled, packs, recovered, fetched, len(recs))
	}
}
