package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestBacklogRemoteUnnamedRecovery2419(t *testing.T) {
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
	for _, bundled := range []bool{false, true} {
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
		must(RemoteInit(root, remoteConfig{Endpoint: srv.URL, Bucket: "remote-packs", Prefix: fmt.Sprintf("recover-%v", bundled), Region: "us-east-1"}))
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
		rs, e := remoteStoreFor(root)
		must(e)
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
			key := "packs/" + id + packFileSuffix
			size, e := rs.head(context.Background(), key)
			if bundled {
				if !errors.Is(e, errRemoteMissing) {
					t.Fatal("bundle-only does not name single object", size, e)
				}
				if _, e = os.Stat(sidePath); !os.IsNotExist(e) {
					t.Fatal("unknown invented sidecar")
				}
				must(os.WriteFile(sidePath, original, 0600))
				must(f.Close())
				continue
			}
			must(e)
			if size != fi.Size() {
				t.Fatal("exact size")
			}
			var buf bytes.Buffer
			must(rs.stream(context.Background(), key, size, func() io.Writer { buf.Reset(); return &buf }))
			if int64(buf.Len()) != size {
				t.Fatal("complete remote read")
			}
			fetched += size
			work := t.TempDir()
			full := filepath.Join(work, id+packFileSuffix)
			must(os.WriteFile(full, buf.Bytes(), 0600))
			inf, entries, e := verifyPackFile(full)
			must(e)
			if inf.id != id || inf.size != size {
				t.Fatal("verified pack identity")
			}
			rf, e := os.Open(full)
			must(e)
			got, e := readPackIndexIdentity(rf, size)
			must(e)
			if got != local {
				t.Fatal("exact local vs verified actual remote index")
			}
			candidate := remoteSidecar{Version: remoteSidecarVersion, ID: id, Key: key, Size: size, IndexOffset: int64(got.offset), ObjectSize: size, ObjectSHA256: fmt.Sprintf("%x", sha256.Sum256(buf.Bytes()))}
			ri, e := buildRemoteReadIndex(rf, id, entries, 0)
			must(e)
			if !remoteReadIndexBuild {
				ri = nil
			}
			if len(ri) > 0 && int64(len(ri)) <= candidate.IndexOffset-packHeaderSize {
				candidate.ReadIndexBytes = int64(len(ri))
				candidate.ReadIndexSHA256 = fmt.Sprintf("%x", sha256.Sum256(ri))
			} else {
				ri = nil
			}
			must(candidate.validate())
			stub, e := writeRemoteStub(work, rf, candidate, ri)
			must(e)
			must(rf.Close())
			a, e := os.ReadFile(stub)
			must(e)
			b, e := os.ReadFile(pp)
			must(e)
			if !bytes.Equal(a, b) {
				t.Fatal("existing stub differs from current verified reconstruction")
			}
			must(checkRemoteStub(stub, &remoteBody{root: root, side: candidate}, got, nil))
			must(f.Close())
			if candidate != expected {
				t.Fatal("post-only exact native original sidecar", candidate, expected)
			}
			data, e := json.Marshal(candidate)
			must(e)
			must(writeFileDurable(filepath.Dir(sidePath), sidePath, data))
			recovered++
			t.Logf("native rooted=%v exact_pack=%s object_bytes=%d reconstructed_sidecar=%d read_index=%d", local.rooted, id, size, len(data), len(ri))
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
		if !bundled && recovered != packs || bundled && recovered != 0 {
			t.Fatal("exact bounded recovery result", bundled, recovered)
		}
		t.Logf("bundle=%v actual_packs=%d repaired_single_sidecars=%d signed_full_object_bytes=%d native_reopened_records=%d", bundled, packs, recovered, fetched, len(recs))
	}
}
