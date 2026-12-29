package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func TestBacklogNativeSQLiteWALForkCapture3747(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	base := "/workspace/scratch/59970b1bf780/zs-wal3747"
	receipt := "/tmp/zs-resume/studies/3747/out/producer.json"
	type file struct {
		Name, SHA string
		Size      int64
	}
	type stage struct {
		Stage, Parent string
		Files         []file
		Sem           string `json:"semantic_sha"`
	}
	var m struct{ Stages []stage }
	raw, e := os.ReadFile(receipt)
	must(e)
	must(json.Unmarshal(raw, &m))
	if len(m.Stages) != 5 {
		t.Fatal("actual cut count")
	}
	load := func(x stage, f file) []byte {
		b, e := os.ReadFile(filepath.Join(base, x.Stage, f.Name))
		must(e)
		h := sha256.Sum256(b)
		if int64(len(b)) != f.Size || hex.EncodeToString(h[:]) != f.SHA {
			t.Fatal("external native input", x.Stage, f.Name)
		}
		return b
	}
	for _, block := range []int{4096, 65536} {
		t.Run(fmt.Sprint(block), func(t *testing.T) {
			s, e := OpenStore(t.TempDir())
			must(e)
			defer func() {
				if s != nil {
					s.Close()
				}
			}()
			roots := map[string]map[string]*VolumeRoot{}
			stages := map[string]stage{}
			captures := map[string]*CaptureResult{}
			for _, x := range m.Stages {
				roots[x.Stage] = map[string]*VolumeRoot{}
				stages[x.Stage] = x
				var members []CaptureMember
				for _, f := range x.Files {
					b := load(x, f)
					var w *VolumeWriter
					var old []byte
					if x.Parent == "" {
						w, e = s.volumeCreateWriter(f.Size, VolumeGeometry{Block: block})
						must(e)
					} else {
						pr := roots[x.Parent][f.Name]
						if pr == nil {
							t.Fatal("parent root")
						}
						fork, e := s.VolumeFork(pr.Volume, pr.Gen)
						must(e)
						w, e = s.VolumeOpenWriter(fork.Volume, fork.Gen)
						must(e)
						must(w.Resize(f.Size))
						parent := stages[x.Parent]
						for _, g := range parent.Files {
							if g.Name == f.Name {
								old = load(parent, g)
								break
							}
						}
					}
					changed := int64(0)
					for off := 0; off < len(b); off += block {
						end := min(off+block, len(b))
						if end <= len(old) && bytes.Equal(b[off:end], old[off:end]) {
							continue
						}
						n, e := w.WriteAt(b[off:end], int64(off))
						must(e)
						if n != end-off {
							t.Fatal("short write")
						}
						changed += int64(n)
					}
					root, e := w.Commit()
					must(e)
					must(w.Close())
					roots[x.Stage][f.Name] = root
					members = append(members, CaptureMember{Name: f.Name, Kind: "volume", ID: root.Volume})
					t.Logf("actual stage=%s block=%d file=%s logical=%d changed=%d", x.Stage, block, f.Name, f.Size, changed)
				}
				c, e := s.CaptureTake(CaptureRequest{Version: captureVersion, Series: newUUIDv7(), Operation: newUUIDv7(), New: true, Name: x.Stage, Declared: x.Sem, Members: members}, nil)
				must(e)
				captures[x.Stage] = c
			}
			verify := func(x stage) {
				c := captures[x.Stage]
				got, e := s.CaptureVerify(c.Series, c.Generation)
				must(e)
				if got.Commitment != c.Commitment || got.Declared != x.Sem || len(got.Members) != 2 {
					t.Fatal("capture proof", x.Stage)
				}
				dir := t.TempDir()
				for _, m := range got.Members {
					want := roots[x.Stage][m.Name]
					if want == nil || want.Volume != m.ID || want.Gen != m.Generation {
						t.Fatal("member identity", x.Stage, m.Name)
					}
					r, e := s.VolumeOpenReader(m.ID, m.Generation)
					must(e)
					var expected file
					for _, f := range x.Files {
						if f.Name == m.Name {
							expected = f
							break
						}
					}
					if expected.Name == "" || m.Bytes != expected.Size {
						t.Fatal("member length")
					}
					out, e := os.Create(filepath.Join(dir, m.Name))
					must(e)
					h := sha256.New()
					n, e := io.Copy(io.MultiWriter(out, h), io.NewSectionReader(r, 0, expected.Size))
					must(e)
					must(out.Close())
					must(r.Close())
					if n != expected.Size || hex.EncodeToString(h.Sum(nil)) != expected.SHA {
						t.Fatal("native restored physical input", x.Stage, m.Name)
					}
				}
				output, e := exec.Command("python", "/tmp/zs-resume/studies/3747/verify.py", receipt, x.Stage, dir).CombinedOutput()
				if e != nil {
					t.Fatalf("actual external SQLite verification: %v %s", e, output)
				}
				t.Logf("external sqlite %s", output)
			}
			for _, x := range m.Stages {
				verify(x)
			}
			z, e := s.Verify(true)
			must(e)
			if !z.OK() {
				t.Fatal(z.Issues)
			}
			path := s.root
			must(s.Close())
			s = nil
			s, e = OpenStore(path)
			must(e)
			for _, x := range m.Stages {
				verify(x)
			}
		})
	}
}
