package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"os"
	"path/filepath"
	"syscall"
	"testing"
	"time"
)

type sourcePack4676 struct {
	path     string
	data     []byte
	hash     [32]byte
	physical int64
}

func TestMA4676Ext4CoalesceBeforeOffload(t *testing.T) {
	mount := os.Getenv("MA4664_FS")
	if mount == "" {
		t.Fatal("missing ext4 fixture root")
	}
	remoteFixture := newDF22Remote(t)
	for _, bodySize := range []int{6144, 32768} {
		for _, width := range []int{4, 32} {
			label := fmt.Sprintf("%d-%d", bodySize, width)
			t.Run(label, func(t *testing.T) {
				must := func(e error) {
					t.Helper()
					if e != nil {
						t.Fatal(e)
					}
				}
				root, e := os.MkdirTemp(mount, "zs-coalesce-")
				must(e)
				defer os.RemoveAll(root)
				var fs syscall.Statfs_t
				must(syscall.Statfs(root, &fs))
				if fs.Type != 0xEF53 || fs.Bsize != 4096 {
					t.Fatal("unexpected fixture filesystem", fs.Type, fs.Bsize)
				}
				store, e := OpenStore(root)
				must(e)
				must(store.Close())
				df22Init(t, root, remoteFixture, "ma4676/"+label)
				store, e = OpenStore(root)
				must(e)
				defer func() {
					if store != nil {
						store.Close()
					}
					closeRemoteStore(root)
				}()
				must(store.prepareTier(tierCold))
				const n = 32
				roots := make([]sourcePack4676, n)
				var initial int64
				for i := range roots {
					payload := make([]byte, bodySize)
					for j := range payload {
						payload[j] = byte(i*71 + j*19 + j/31)
					}
					binary.LittleEndian.PutUint64(payload[:8], uint64(i+1))
					sum := sha256.Sum256(payload)
					b, e := store.newPackBuilder(tierCold, nil, 1)
					must(e)
					b.addEncoded(sum, len(payload), payload, packCodecRaw)
					p, entries, e := b.Finish()
					must(e)
					if len(entries) != 1 {
						t.Fatal("unexpected original pack shape", i)
					}
					roots[i] = sourcePack4676{p, payload, sum, allocatedBytes(p)}
					initial += roots[i].physical
				}
				read := func(r sourcePack4676) []byte {
					t.Helper()
					f, e := os.Open(r.path)
					must(e)
					defer f.Close()
					st, e := f.Stat()
					must(e)
					idx, _, e := readPackLayout(f, st.Size())
					must(e)
					if len(idx) != 1 || idx[0].sha != r.hash || idx[0].codec != packCodecRaw {
						t.Fatal("original pack proof")
					}
					got := make([]byte, idx[0].stored)
					_, e = f.ReadAt(got, int64(idx[0].off))
					must(e)
					if sha256.Sum256(got) != r.hash || !bytes.Equal(got, r.data) {
						t.Fatal("old exact source payload")
					}
					return got
				}
				used, peak := initial, initial
				var localRewritten, logicalRewrite int64
				cohort := remoteCohort(map[string]struct{}{"synthetic-preserved-owner": {}}, false)
				var replacements []offloadMember
				for at := 0; at < n; at += width {
					span := roots[at:min(n, at+width)]
					b, e := store.newPackBuilder(tierCold, nil, len(span))
					must(e)
					for _, r := range span {
						wire := read(r)
						b.addEncoded(r.hash, len(wire), wire, packCodecRaw)
					}
					file, idx, e := b.Finish()
					must(e)
					info, e := store.publishPack(tierCold, file, idx)
					must(e)
					must(syncDir(filepath.Dir(info.path)))
					blocks := allocatedBytes(info.path)
					used += blocks
					peak = max(peak, used)
					localRewritten += blocks
					logicalRewrite += info.size
					for _, r := range span {
						must(os.Remove(r.path))
						used -= r.physical
					}
					must(syncDir(tierTmpDir(root, tierCold)))
					replacements = append(replacements, offloadMember{info: info, cohort: cohort, mod: time.Unix(1+int64(at), 0)})
				}
				if used != localRewritten || len(replacements) != n/width {
					t.Fatal("replacement block/roster accounting")
				}
				opt := DefaultRemoteOffloadOptions()
				waves := planRemoteObjects(replacements, opt)
				if len(waves) != 1 || len(waves[0]) != len(replacements) {
					t.Fatal("stock grouping shape", len(waves))
				}
				client, e := remoteStoreFor(root)
				must(e)
				size, verified, reportedStubs, e := store.offloadObject(t.Context(), client, waves[0], false)
				must(e)
				if size != verified {
					t.Fatal("full signed proof", size, verified)
				}
				var stubs, sidecars int64
				for _, p := range replacements {
					stubs += allocatedBytes(p.info.path)
					sidecars += allocatedBytes(remoteSidecarPath(p.info.path))
				}
				if stubs != reportedStubs || sidecars <= 0 {
					t.Fatal("reported stub/sidecar allocation", stubs, reportedStubs, sidecars)
				}
				must(store.Close())
				store = nil
				closeRemoteStore(root)
				store, e = OpenStore(root)
				must(e)
				client, e = remoteStoreFor(root)
				must(e)
				before := client.snapshot()
				for _, r := range roots {
					got, e := store.casRead(r.hash)
					must(e)
					if !bytes.Equal(got, r.data) || sha256.Sum256(got) != r.hash {
						t.Fatal("signed reopened content")
					}
				}
				after := client.snapshot()
				if after.Gets <= before.Gets {
					t.Fatal("signed provider never served the reopened native reads")
				}
				t.Logf("MA4676 body=%d width=%d originals=%d merged=%d initial_blocks=%d pre_offload_peak_blocks=%d merge_blocks=%d merge_wire=%d final_stub_blocks=%d final_sidecar_blocks=%d signed_remote_bytes=%d reopen_gets=%d",
					bodySize, width, n, len(replacements), initial, peak, localRewritten, logicalRewrite, stubs, sidecars, size, after.Gets-before.Gets)
			})
		}
	}
}
