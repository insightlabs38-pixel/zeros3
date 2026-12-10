package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io"
	"os"
	"testing"
)

func TestMA948ManifestParseWindow(t *testing.T) {
	for _, f := range []struct{ name, file, native string }{
		{"large", "../../lr-git-semantic/data/curl-lvl1.pack", "ab62d94eef0b6c03a49214422ea05b26cd8aabaf916c4c780ae53dec9c4cf995"},
		{"medium", "../../lr-git-semantic/data/nginx-lvl9.pack", "b5cc1c1d652c26ecb15f35626bb3592b4690270a9f748c4cccb1afaf65505957"},
		{"sha256", "../../ma820/source/testing-harnesses/z3/gitz3/testdata/sha256-ofs.pack", "a93552b6177f121583ae7ec881613d3da70f9dbf93da10390d51c97262d6cc14"},
	} {
		for _, explicit := range []bool{false, true} {
			t.Run(f.name, func(t *testing.T) {
				raw, e := os.ReadFile(f.file)
				mustOK(t, e)
				l := newAuthLab(t)
				l.put("sample.pack", raw)
				var ra io.ReaderAt
				if explicit {
					ra = bytes.NewReader(raw)
				}
				root, _, e := l.s.repConstructAt(l.man("sample.pack"), ra, nil, 0, true)
				mustOK(t, e)
				if hex.EncodeToString(root.Rep[:]) != f.native {
					t.Fatal("native representation identity differs")
				}
				src := l.s.newRepSource(root.Descs, nil)
				defer src.close()
				env := &repEnv{Src: src, Limits: repProdLimits}
				var out bytes.Buffer
				n, h, e := env.reconstruct(root.Rep, &out)
				mustOK(t, e)
				if n != int64(len(raw)) || h != sha256.Sum256(raw) || !bytes.Equal(out.Bytes(), raw) {
					t.Fatal("native full replay differs")
				}
				t.Logf("fixture=%s explicit=%v native=%x bytes=%d", f.name, explicit, root.Rep, n)
				if f.name == "large" && !explicit {
					body := l.s.newManifestReaderAt(l.man("sample.pack"))
					defer body.close()
					w := &repGitParseReader{r: body, size: int64(len(raw))}
					var b [16]byte
					_, e = w.ReadAt(b[:], 4)
					mustOK(t, e)
					l.s.rep.stopping.Store(true)
					defer l.s.rep.stopping.Store(false)
					if _, e = w.ReadAt(b[:], 4); !errors.Is(e, errRepBuildStopped) {
						t.Fatalf("cached read ignored stop: %v", e)
					}
				}

			})
		}
	}
}
