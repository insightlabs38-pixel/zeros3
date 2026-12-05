package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func BenchmarkMA38Publish(b *testing.B) {
	for _, binary := range []bool{false, true} {
		for _, n := range []int{32, 40 << 10, 80 << 10} {
			b.Run(fmt.Sprintf("binary-%t/meta-%d", binary, n), func(b *testing.B) {
				l := newRepLab(b, repModeOff)
				l.s.writeBinaryManifests = binary
				body := bytes.Repeat([]byte{7, 1, 0, 3}, 256)
				meta := map[string]string{"padding": strings.Repeat("ab-", n/3)}
				baseline, e := l.s.PutObject("b", "preflight", body, "application/octet-stream", meta)
				if e != nil {
					b.Fatal(e)
				}
				raw, e := l.s.loadManifestBytes(baseline.manifestUUID, baseline.manifestSHA256)
				if e != nil || (len(raw) > segInlineManifestMax) != (n > segInlineManifestMax) {
					b.Fatalf("case does not hit boundary: len=%d err=%v", len(raw), e)
				}
				b.ReportAllocs()
				var id int
				for b.Loop() {
					_, e := l.s.PutObject("b", fmt.Sprintf("unique-%08d", id), body, "application/octet-stream", meta)
					if e != nil {
						b.Fatal(e)
					}
					id++
				}
			})
		}
	}
}

func TestMA38PublishIdentity(t *testing.T) {
	for _, binary := range []bool{false, true} {
		for _, n := range []int{32, 40 << 10, 80 << 10} {
			t.Run(fmt.Sprintf("binary-%t/meta-%d", binary, n), func(t *testing.T) {
				l := newRepLab(t, repModeOff)
				l.s.writeBinaryManifests = binary
				meta := map[string]string{"padding": strings.Repeat("ab-", n/3)}
				want := bytes.Repeat([]byte("same body, real segment entry"), 31)
				root, e := l.s.PutObject("b", "obj", want, "application/octet-stream", meta)
				if e != nil {
					t.Fatal(e)
				}
				l.s.sealSegments()
				l.offline(func() {})
				raw, e := l.s.loadManifestBytes(root.manifestUUID, root.manifestSHA256)
				if e != nil || sha256.Sum256(raw) != root.manifestSHA256 || bytes.HasPrefix(raw, []byte(manifestBinMagic)) != binary {
					t.Fatalf("raw identity: %v", e)
				}
				_, e = os.Stat(filepath.Join(l.dir, "manifests", root.manifestUUID+".json"))
				if len(raw) > segInlineManifestMax && e != nil || len(raw) <= segInlineManifestMax && !os.IsNotExist(e) {
					t.Fatalf("wrong layout for manifest size %d, err=%v", len(raw), e)
				}
				got, e := l.s.readVerifiedManifest(root.manifestUUID, root.manifestSHA256)
				if e != nil || len(got.Metadata) != 1 || got.Metadata[0].Value != meta["padding"] || got.TotalLength != int64(len(want)) {
					t.Fatalf("root contents: %v", e)
				}
				if v, e := l.s.Verify(true); e != nil || !v.OK() {
					t.Fatalf("verify: %v %+v", e, v)
				}
			})
		}
	}
}
