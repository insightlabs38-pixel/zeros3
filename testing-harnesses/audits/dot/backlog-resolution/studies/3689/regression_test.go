package main

import (
	"bytes"
	"crypto/sha1"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"hash"
	"io"
	"os"
	"path/filepath"
	"sort"
	"testing"
)

func narGitIdentity3689(v *NARView, algorithm string, legacy bool) ([]byte, error) {
	var newHash func() hash.Hash
	switch algorithm {
	case "sha256":
		newHash = sha256.New
	case "sha1":
		newHash = sha1.New
	default:
		return nil, fmt.Errorf("unsupported Git identity algorithm")
	}
	root, e := v.Node(0)
	if e != nil {
		return nil, e
	}
	if !legacy && (root.Kind == "symlink" || root.Kind == "regular" && root.Executable) {
		return nil, fmt.Errorf("bare root mode not represented by Git blob")
	}
	ids := make([][]byte, v.NodeCount())
	modes := make([]string, len(ids))
	scratch := make([]byte, 128<<10)
	for i := len(ids) - 1; i >= 0; i-- {
		n, e := v.Node(i)
		if e != nil {
			return nil, e
		}
		h := newHash()
		switch n.Kind {
		case "regular":
			modes[i] = "100644"
			if n.Executable {
				modes[i] = "100755"
			}
			fmt.Fprintf(h, "blob %d\x00", n.Size)
			f, e := v.OpenFile(i)
			if e != nil {
				return nil, e
			}
			count, e := io.CopyBuffer(h, io.NewSectionReader(f, 0, n.Size), scratch)
			if e != nil || count != n.Size {
				return nil, fmt.Errorf("Git blob read %v", e)
			}
		case "symlink":
			modes[i] = "120000"
			target, e := v.Readlink(i)
			if e != nil {
				return nil, e
			}
			fmt.Fprintf(h, "blob %d\x00", len(target))
			io.WriteString(h, target)
		case "directory":
			modes[i] = "40000"
			type entry struct {
				name, sortKey, mode string
				oid                 []byte
			}
			cl := make([]entry, 0, n.Children)
			total := int64(0)
			e = v.ListDir(i, func(c NARNode) error {
				if !(c.ID > i && c.ID < len(ids) && len(ids[c.ID]) == h.Size()) {
					return fmt.Errorf("child hash unavailable")
				}
				name, e := v.Name(c.ID)
				if e != nil {
					return e
				}
				key := name
				if c.Kind == "directory" {
					key += "/"
				}
				cl = append(cl, entry{name, key, modes[c.ID], ids[c.ID]})
				total += int64(len(modes[c.ID]) + 1 + len(name) + 1 + len(ids[c.ID]))
				return nil
			})
			if e != nil {
				return nil, e
			}
			sort.Slice(cl, func(i, j int) bool { return cl[i].sortKey < cl[j].sortKey })
			fmt.Fprintf(h, "tree %d\x00", total)
			for _, c := range cl {
				io.WriteString(h, c.mode)
				h.Write([]byte(" "))
				io.WriteString(h, c.name)
				h.Write([]byte{0})
				h.Write(c.oid)
			}
		default:
			return nil, fmt.Errorf("unsupported NAR kind")
		}
		ids[i] = h.Sum(nil)
	}
	return ids[0], nil
}
func TestBacklogNativeNARGitIdentity3689(t *testing.T) {
	b, e := os.ReadFile("/tmp/zs-resume/studies/3688/out/result.json")
	if e != nil {
		t.Fatal(e)
	}
	var rows []struct {
		Name, Alg string
		GitHash   string `json:"git_hash"`
		NarSHA    string `json:"nar_sha"`
		Legacy    bool   `json:"legacy_bare_nonregular_accepted"`
		Exact     bool
	}
	if e = json.Unmarshal(b, &rows); e != nil {
		t.Fatal(e)
	}
	base := "/workspace/scratch/59970b1bf780"
	negBytes, e := os.ReadFile("/tmp/zs-resume/studies/3686/out/result.json")
	if e != nil {
		t.Fatal(e)
	}
	var negatives struct {
		Negative []struct{ Name, SHA string } `json:"negative_official_dumps"`
	}
	if e = json.Unmarshal(negBytes, &negatives); e != nil {
		t.Fatal(e)
	}
	negByName := map[string]string{}
	for _, n := range negatives.Negative {
		negByName[n.Name] = n.SHA
	}

	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	type rootInfo struct {
		r    *VolumeRoot
		size int64
	}
	roots := map[string]rootInfo{}
	for _, p := range rows {
		t.Run(p.Name+"-"+p.Alg, func(t *testing.T) {
			if !p.Exact {
				t.Fatal("actual external identity missing")
			}
			r, ok := roots[p.Name]
			if !ok {
				file := filepath.Join(base, "zs-nar3543", p.Name+".nar")
				switch p.Name {
				case "mode-directory":
					file = filepath.Join(base, "zs-nix-git3688-mode.nar")
				case "executable", "link":
					file = filepath.Join(base, "zs-nix-ca3686", p.Name+".nar")
				}
				raw, e := os.ReadFile(file)
				if e != nil {
					t.Fatal(e)
				}
				expectedSHA := p.NarSHA
				if expectedSHA == "" {
					expectedSHA = negByName[p.Name]
				}
				if expectedSHA == "" || fmt.Sprintf("%x", sha256.Sum256(raw)) != expectedSHA {
					t.Fatal("actual producer NAR")
				}
				envelope := append(bytes.Repeat([]byte{0x44}, 13), raw...)
				envelope = append(envelope, []byte("suffix")...)
				root, e := s.VolumeImport(bytes.NewReader(envelope), int64(len(envelope)), VolumeGeometry{})
				if e != nil {
					t.Fatal(e)
				}
				r = rootInfo{root, int64(len(raw))}
				roots[p.Name] = r
			}
			v, e := s.VolumeOpenNAR(r.r.Volume, r.r.Gen, 13, r.size)
			if e != nil {
				t.Fatal(e)
			}
			defer v.Close()
			got, e := narGitIdentity3689(v, p.Alg, p.Legacy)
			if e != nil || hex.EncodeToString(got) != p.GitHash {
				t.Fatal("actual native NAR Git identity", hex.EncodeToString(got), p.GitHash, e)
			}
			if p.Legacy {
				if _, e = narGitIdentity3689(v, p.Alg, false); e == nil {
					t.Fatal("strict current bare root accepted")
				}
			}
			t.Logf("actual native NAR nodes=%d exact Git %s legacyBare=%v", v.NodeCount(), p.Alg, p.Legacy)
		})
	}
	v, e := s.Verify(true)
	if e != nil || !v.OK() {
		t.Fatal("native deep", e, v)
	}
}
