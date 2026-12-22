package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

func TestBacklogRef74(t *testing.T) {
	roots := []string{os.Getenv("ZEROS3_REF65_STRUCTURED"), os.Getenv("ZEROS3_REF72_STRUCTURED")}
	if roots[0] == "" {
		t.Fatal("missing structured corpus")
	}
	for _, root := range roots {
		if root == "" {
			continue
		}
		ds, e := os.ReadDir(root)
		if e != nil {
			t.Fatal(e)
		}
		for _, d := range ds {
			if !d.IsDir() {
				continue
			}
			if _, e = os.Stat(filepath.Join(root, d.Name()+".manifest.tsv")); e != nil {
				continue
			}
			// The large FormatJS/CLDR panels are explicit control cases in separate test invocation.
			t.Run(d.Name(), func(t *testing.T) {
				var files []string
				e := filepath.WalkDir(filepath.Join(root, d.Name()), func(path string, de os.DirEntry, e error) error {
					if e != nil {
						return e
					}
					if !de.IsDir() {
						files = append(files, path)
					}
					return nil
				})
				if e != nil {
					t.Fatal(e)
				}
				slices.Sort(files)
				type object struct {
					key  string
					sha  [32]byte
					size int64
					desc []syncChunkDescriptor
				}
				var roots []object
				rec := map[[32]byte][]byte{}
				var batch []compactCandidate
				for i, path := range files {
					b, e := os.ReadFile(path)
					if e != nil {
						t.Fatal(e)
					}
					if len(b) == 0 {
						continue
					}
					o := object{key: fmt.Sprintf("o%05d", i), sha: sha256.Sum256(b), size: int64(len(b))}
					ch := newCDCChunker(bytes.NewReader(b))
					for {
						v, e := ch.nextView()
						if e == io.EOF {
							break
						}
						if e != nil {
							t.Fatal(e)
						}
						sum := sha256.Sum256(v)
						if _, ok := rec[sum]; !ok {
							rec[sum] = bytes.Clone(v)
							batch = append(batch, compactCandidate{sum: sum, size: int64(len(v))})
						}
						o.desc = append(o.desc, syncChunkDescriptor{SHA256: hex.EncodeToString(sum[:]), Length: int64(len(v))})
					}
					ch.release()
					roots = append(roots, o)
				}
				read := func(s [32]byte) ([]byte, error) {
					b, ok := rec[s]
					if !ok {
						return nil, fmt.Errorf("record absent")
					}
					return b, nil
				}
				for arm := 0; arm < 2; arm++ {
					packRefPresetOn = arm == 1
					dir := t.TempDir()
					s, e := OpenStore(dir)
					if e != nil {
						t.Fatal(e)
					}
					if e = s.CreateBucket("b"); e != nil {
						t.Fatal(e)
					}
					at := time.Now()
					p, es, e := s.stagePack(tierHot, batch, read, func(_ compactCandidate, e error) error { return e }, newPackCompressor())
					if e != nil {
						t.Fatal(e)
					}
					stage := time.Since(at)
					fi, e := os.Stat(p)
					if e != nil {
						t.Fatal(e)
					}
					pg, np, rel := 0, 0, 0
					for _, row := range es {
						if isRefPage(row.codec) {
							pg++
						}
						if row.codec == packCodecRefPreset {
							np++
						}
						if row.codec == packCodecRel {
							rel++
						}
					}
					at = time.Now()
					_, e = s.publishPack(tierHot, p, es)
					if e != nil {
						t.Fatal(e)
					}
					pub := time.Since(at)
					if slices.Contains(s.formatSnapshot().Features, packRefPresetFeature) != (np > 0) {
						t.Fatal("format gate differs from page coding")
					}
					at = time.Now()
					for _, row := range batch {
						b, e := s.casRead(row.sum)
						if e != nil || !bytes.Equal(b, rec[row.sum]) {
							t.Fatalf("native pack read %v", e)
						}
					}
					readTime := time.Since(at)
					// Publish each true source object using already stored exact chunks.
					srv := NewServer(s, Credentials{}, "us-east-1")
					for _, o := range roots {
						req := syncCommitRequest{Protocol: zeros3SyncProtocolVersion, CDC: zeros3SyncCDCFormat, Hash: zeros3SyncHashAlgorithm, Bucket: "b", Key: o.key, Chunks: o.desc, ObjectSHA256: hex.EncodeToString(o.sha[:])}
						func() {
							defer s.beginOp()()
							w := httptest.NewRecorder()
							srv.commitSyncRequest(w, req)
							if w.Code != 200 {
								t.Fatalf("commit %d %s", w.Code, w.Body.String())
							}
						}()
					}
					v, e := s.Verify(true)
					if e != nil || !v.OK() {
						t.Fatalf("verify %v %+v", e, v.Issues)
					}
					s.Close()
					if old := os.Getenv("ZEROS3_REF74_OLD"); old != "" {
						out, err := exec.Command(old, "verify", "-store", dir, "-deep").CombinedOutput()
						if np > 0 {
							if err == nil || !strings.Contains(string(out), "packref2") {
								t.Fatalf("old reader did not refuse new feature: %v %s", err, out)
							}
							t.Log("exact old owner binary refused new feature")
						} else if err != nil {
							t.Fatalf("old owner failed on compatible pack: %v %s", err, out)
						}
					}
					s, e = OpenStore(dir)
					if e != nil {
						t.Fatal(e)
					}
					v, e = s.Verify(true)
					if e != nil || !v.OK() {
						t.Fatalf("reopen verify %v %+v", e, v.Issues)
					}
					for _, o := range roots {
						entry, m, e := s.HeadObject("b", o.key)
						if e != nil || entry.size != o.size || m.ObjectSHA256 != hex.EncodeToString(o.sha[:]) {
							t.Fatalf("reopen identity %v", e)
						}
					}
					s.Close()
					t.Logf("arm=%d actual_objects=%d records=%d pages=%d preset=%d rel=%d pack_bytes=%d stage=%s publish=%s exact_chunk_read=%s", arm, len(roots), len(batch), pg, np, rel, fi.Size(), stage, pub, readTime)
				}
				packRefPresetOn = false
			})
		}
	}
}
