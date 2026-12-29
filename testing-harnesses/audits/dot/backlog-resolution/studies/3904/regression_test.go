package main

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"testing"
)

func TestBacklogNativeGPTProof3904(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	type span struct {
		Offset, Length int64
		SHA            string
	}
	var files []struct {
		File, SourceSHA string
		Size            int64
		Sector          int
		Ranges          []span
	}
	var m []struct {
		File      string
		SourceSHA string `json:"source_sha"`
		Size      int64
		Sector    int
		Ranges    []span
	}
	b, e := os.ReadFile("/tmp/zs-resume/studies/3904/out/producer.json")
	must(e)
	must(json.Unmarshal(b, &m))
	for _, v := range m {
		files = append(files, struct {
			File, SourceSHA string
			Size            int64
			Sector          int
			Ranges          []span
		}{v.File, v.SourceSHA, v.Size, v.Sector, v.Ranges})
	}
	if len(files) != 2 {
		t.Fatal("actual GPT sector controls")
	}
	s, e := OpenStore(t.TempDir())
	must(e)
	defer s.Close()
	out := os.Getenv("ZS3904_OUT")
	if out == "" {
		t.Fatal("receiver directory")
	}
	for i, src := range files {
		path := filepath.Join("/workspace/scratch/59970b1bf780/zs-gpt3427", src.File)
		f, e := os.Open(path)
		must(e)
		h := sha256.New()
		n, e := io.Copy(h, f)
		must(e)
		must(f.Close())
		if n != src.Size || fmt.Sprintf("%x", h.Sum(nil)) != src.SourceSHA {
			t.Fatal("source pin")
		}
		root, e := s.VolumeImportFile(path, VolumeGeometry{Block: 4096, Fanout: 64})
		must(e)
		rd, e := s.VolumeOpenReader(root.Volume, root.Gen)
		must(e)
		var q []VolumeProofRange
		var selected int64
		for _, r := range src.Ranges {
			a := make([]byte, r.Length)
			n, e := rd.ReadAt(a, r.Offset)
			must(e)
			if int64(n) != r.Length || fmt.Sprintf("%x", sha256.Sum256(a)) != r.SHA {
				t.Fatal("native stock exact GPT region")
			}
			q = append(q, VolumeProofRange{r.Offset, r.Length})
			selected += r.Length
		}
		must(rd.Close())
		wire, e := s.VolumeRangeProof(root.Volume, root.Gen, q, 32<<20, selected)
		must(e)
		v, e := s.Verify(true)
		must(e)
		if !v.OK() {
			t.Fatal(v.Issues)
		}
		must(s.VolumeDelete(root.Volume))
		got, e := VerifyVolumeRangeProof(root.Volume, root.Gen, root.Commitment(), q, wire, int64(len(wire)), selected)
		must(e)
		for j, v := range got {
			r := src.Ranges[j]
			if int64(len(v)) != r.Length || fmt.Sprintf("%x", sha256.Sum256(v)) != r.SHA {
				t.Fatal("exact offline region")
			}
			must(os.WriteFile(filepath.Join(out, fmt.Sprintf("%d-%d.bin", i, j)), v, 0600))
		}
		t.Logf("actual GPT sector=%d logical=%d selected=%d nativeProofWire=%d sourceRetired=true", src.Sector, src.Size, selected, len(wire))
	}
}
