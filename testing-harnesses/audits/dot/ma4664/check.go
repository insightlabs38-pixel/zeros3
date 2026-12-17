package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"os"
	"syscall"
	"testing"
	"time"
)

func TestMA4664Ext4OffloadResidency(t *testing.T) {
	mount := os.Getenv("MA4664_FS")
	if mount == "" {
		t.Fatal("missing explicit ext4 root")
	}
	r := newDF22Remote(t)
	for _, size := range []int{6144, 32768, 131072} {
		t.Run(fmt.Sprint(size), func(t *testing.T) {
			must := func(e error) {
				t.Helper()
				if e != nil {
					t.Fatal(e)
				}
			}
			root, e := os.MkdirTemp(mount, "zs-native-residency-")
			must(e)
			defer os.RemoveAll(root)
			var fs syscall.Statfs_t
			must(syscall.Statfs(root, &fs))
			if fs.Type != 0xEF53 || fs.Bsize != 4096 {
				t.Fatal("not 4 KiB ext4", fs.Type, fs.Bsize)
			}
			s, e := OpenStore(root)
			must(e)
			must(s.Close())
			df22Init(t, root, r, fmt.Sprintf("ma4664-%d", size))
			s, e = OpenStore(root)
			must(e)
			defer func() {
				if s != nil {
					s.Close()
				}
				closeRemoteStore(root)
			}()
			must(s.prepareTier(tierCold))
			const rows = 32
			cohort := remoteCohort(map[string]struct{}{"one-fixture-owner": {}}, false)
			members := make([]offloadMember, rows)
			bodies := map[[32]byte][]byte{}
			var before int64
			for i := range members {
				body := make([]byte, size)
				for j := range body {
					body[j] = byte(i*71 + j*19 + j/31)
				}
				binary.LittleEndian.PutUint64(body[:8], uint64(i+1))
				hash := sha256.Sum256(body)
				bodies[hash] = body
				b, e := s.newPackBuilder(tierCold, nil, 1)
				must(e)
				b.addEncoded(hash, len(body), body, packCodecRaw)
				file, es, e := b.Finish()
				must(e)
				info, e := s.publishPack(tierCold, file, es)
				must(e)
				before += allocatedBytes(info.path)
				members[i] = offloadMember{info: info, mod: time.Unix(1+int64(i), 0), cohort: cohort}
			}
			opt := DefaultRemoteOffloadOptions()
			waves := planRemoteObjects(members, opt)
			if len(waves) != 1 || len(waves[0]) != rows {
				t.Fatal("expected one test group", len(waves))
			}
			remote, e := remoteStoreFor(root)
			must(e)
			bytesRemote, verified, stubs, e := s.offloadObject(t.Context(), remote, waves[0], false)
			must(e)
			if bytesRemote != verified {
				t.Fatal("remote full offload proof", bytesRemote, verified)
			}
			var sbytes, cbytes int64
			for _, m := range members {
				sbytes += allocatedBytes(m.info.path)
				c := allocatedBytes(remoteSidecarPath(m.info.path))
				if c <= 0 {
					t.Fatal("missing allocated sidecar")
				}
				cbytes += c
			}
			if sbytes != stubs {
				t.Fatal("reported stub subset", sbytes, stubs)
			}
			objects, e := imageRemoteInventory(root)
			must(e)
			if len(objects) != 1 {
				t.Fatal("wrong inventory", len(objects))
			}
			for key, object := range objects {
				if object.entry.Size != bytesRemote || len(object.members) != rows {
					t.Fatal("native roster", object.entry.Size, len(object.members))
				}
				must(verifyRemoteObject(t.Context(), remote, key, object))
			}
			must(s.Close())
			s = nil
			closeRemoteStore(root)
			s, e = OpenStore(root)
			must(e)
			remote, e = remoteStoreFor(root)
			must(e)
			pre := remote.snapshot()
			for hash, want := range bodies {
				got, e := s.casRead(hash)
				must(e)
				if !bytes.Equal(got, want) || sha256.Sum256(got) != hash {
					t.Fatal("reopen native signed bytes", hash)
				}
			}
			post := remote.snapshot()
			if post.Gets <= pre.Gets || post.GetBytes <= pre.GetBytes {
				t.Fatal("reopen did not exercise signed data", pre, post)
			}
			t.Logf("MA4664 pack_body=%d packs=%d local_before=%d stub_blocks=%d sidecar_blocks=%d local_after=%d saved=%d remote_signed_bytes=%d reopen_reads=%d",
				size, rows, before, sbytes, cbytes, sbytes+cbytes, before-sbytes-cbytes, bytesRemote, post.Gets-pre.Gets)
		})
	}
}
