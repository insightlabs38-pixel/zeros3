package flate

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"os"
	"slices"
	"testing"
)

func TestBacklogGo1275SourceCompatibility2213(t *testing.T) {
	for _, q := range []struct{ p, plain, wire string }{
		{"/tmp/zs-base223/zeros3.go", "c4969c134c4d26c73f6dc06187daee2d0f1e64e7d3f632db636aa2dba31c9a84", "5b5be6240ff0f7a8341181ed070eff2f5f94b75eccd9a2fa422275e51b63b5f7"},
		{"/tmp/zs-base219/zeros3.go", "f8b8e0af53b5e770a3e36fe67455d721fe5b37a4791f91b03f738bf3cfb62890", "391308998f57ff0ace47945917d3631e9b61189e284eb18f68cb6a8652d57df5"},
		{"/workspace/scratch/59970b1bf780/zs-dot.xdz0Ui/toolchain/go/bin/go", "1db869c560a193573a71be466a34e0d4abb7792d78165c6102cdda069276a3a8", "ca162ed7b7346c2243530fe2d63d9e74f4425de1c20f59bd843e68a509afe55e"},
		{"/workspace/scratch/59970b1bf780/zs-dot.xdz0Ui/toolchain/go/pkg/tool/linux_amd64/compile", "44f05a74e2639ef0dd2ed8b40230d9e443ceaebff7a8ae06f1493b91dbc90bc7", "86ab70f06b422790b758f199cfc8c8fddf34ed486ecc5ea8f41c48bc84cd8214"},
		{"/tmp/zs-resume/oci-fixtures/0e427c87cfcbd2628f9779860e52122099c00eeb3d7ceb57e50533615584e4ff.tar", "9efc800a28724ad1ee1f3ee2516af1b103633e855a1aec99a8680015d02113b4", "9838d19ba1c02fa8fc79e1aa23bad921c3ef0d13bf1a79fb72b99c49f14eb606"},
		{"/tmp/zs-resume/studies/2117/actual.h5", "6473f086c61050950dfcc50c3e3133c24d16f571faa285dfdbd1b70db04728e3", "9eb38bf41d0221d59ef6073089848297bd74953b9ce6ce4b352d9f2944ea0f07"},
		{"/tmp/zs-resume/studies/2170/sdists/zarr-3.5.0.tar.gz", "253a8f901a9447c48a33108bdd82159c33b5ec0fba398f1e693f387653076477", "86e0841546ada357fe5a0ae281839aba5023978f3b787c1e4a0f283534d4ff56"},
	} {
		b, e := os.ReadFile(q.p)
		if e != nil {
			t.Fatal(e)
		}
		b = b[:min(len(b), 20<<20)]
		if fmt.Sprintf("%x", sha256.Sum256(b)) != q.plain {
			t.Fatal("source")
		}
		for _, level := range []int{DefaultCompression, 6} {
			var buf bytes.Buffer
			w, e := NewWriter(&buf, level)
			if e != nil {
				t.Fatal(e)
			}
			for p := b; len(p) > 0; {
				n := min(len(p), 8191)
				if _, e = w.Write(p[:n]); e != nil {
					t.Fatal(e)
				}
				p = p[n:]
			}
			if e = w.Close(); e != nil {
				t.Fatal(e)
			}
			if fmt.Sprintf("%x", sha256.Sum256(buf.Bytes())) != q.wire {
				t.Fatal("exact source patch wire", q.p, level)
			}
			r := NewReader(bytes.NewReader(buf.Bytes()))
			var out bytes.Buffer
			_, e = out.ReadFrom(r)
			r.Close()
			if e != nil || !slices.Equal(b, out.Bytes()) {
				t.Fatal("decode")
			}
			t.Logf("official source patch overlay actual path=%s level=%d raw=%d sha=%s exact", q.p, level, buf.Len(), q.wire)
		}
	}
}
