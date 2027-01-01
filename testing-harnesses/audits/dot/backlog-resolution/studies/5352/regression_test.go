package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sync"
	"testing"
)

type ref5352 struct {
	Label      string
	Frames     int64
	EncodedSHA string
	Fixed      bool
	Reused     int64
	OldRead    int64
}
type fragment5352 struct{ r *bytes.Reader }

func (r fragment5352) Read(p []byte) (int, error) { return r.r.Read(p[:min(len(p), 4093)]) }

type short5352 struct{}

func (short5352) Write(p []byte) (int, error) { return max(0, len(p)-1), nil }
func TestSeekableRevisionNative5352(t *testing.T) {
	ctx := context.Background()
	dir, out, root := os.Getenv("ZS_SOURCE5288"), os.Getenv("ZS_OUTPUT5288"), os.Getenv("ZS_ROOT5352")
	b, e := os.ReadFile(filepath.Join(root, "studies/5341/out/external.json"))
	if e != nil {
		t.Fatal(e)
	}
	var refs []ref5352
	if e = json.Unmarshal(b, &refs); e != nil || len(refs) != 12 {
		t.Fatal("actual reference", e)
	}
	by := map[string]ref5352{}
	for _, r := range refs {
		by[r.Label] = r
	}
	var reports []ref5352
	for _, fam := range []string{"owner", "photo"} {
		for _, fixed := range []bool{false, true} {
			var prior *os.File
			var receipt *ZstdSeekableFrameReceipt
			for i := 0; i < 3; i++ {
				label := fmt.Sprintf("%s-r%d", fam, i)
				raw, e := os.ReadFile(filepath.Join(dir, label+".raw"))
				if e != nil {
					t.Fatal(e)
				}
				archive := label
				if fixed {
					archive += "-fixed"
				}
				want, ok := by[archive]
				if !ok {
					t.Fatal("reference label")
				}
				var baseline, newwire bytes.Buffer
				opts := ZstdSeekableWriteOptions{Fixed: fixed}
				ordinary, e := WriteZstdSeekable(ctx, fragment5352{bytes.NewReader(raw)}, &baseline, opts)
				if e != nil {
					t.Fatal(e)
				}
				var previous io.ReaderAt
				if prior != nil {
					previous = prior
				}
				got, next, stats, e := WriteZstdSeekableRevision(ctx, fragment5352{bytes.NewReader(raw)}, &newwire, opts, previous, receipt, ZstdSeekableRevisionOptions{MaxReceiptEntries: 4096})
				if e != nil || next == nil || got != ordinary || !bytes.Equal(newwire.Bytes(), baseline.Bytes()) || got.EncodedSHA256 != want.EncodedSHA || got.Frames != want.Frames || stats.ReusedFrames != want.Reused || stats.PreviousReadBytes != want.OldRead || stats.ReceiptEntries != len(next.frames) {
					t.Fatal("actual native receipt/identity", archive, got, stats, want, e)
				}
				// Bounded receipt inventory never limits valid output.
				var capped bytes.Buffer
				ci, cr, cs, e := WriteZstdSeekableRevision(ctx, bytes.NewReader(raw), &capped, opts, nil, nil, ZstdSeekableRevisionOptions{MaxReceiptEntries: 1})
				if e != nil || ci != got || cr == nil || cs.ReceiptEntries != 1 || !bytes.Equal(capped.Bytes(), newwire.Bytes()) {
					t.Fatal("bounded inventory", e)
				}
				if prior != nil {
					if _, nr, _, e := WriteZstdSeekableRevision(ctx, bytes.NewReader(raw), io.Discard, opts, nil, receipt, ZstdSeekableRevisionOptions{}); e == nil || nr != nil {
						t.Fatal("missing prior accepted")
					}
					if stats.ReusedFrames > 0 {
						old, e := os.ReadFile(prior.Name())
						if e != nil {
							t.Fatal(e)
						}
						found := false
						for off := 0; off < len(raw); {
							n := min(len(raw)-off, cdcMaxChunkSize)
							if fixed {
								n = min(len(raw)-off, cdcTargetChunkSize)
							} else {
								n = findCDCBoundary(raw[off : off+n])
							}
							h := sha256.Sum256(raw[off : off+n])
							off += n
							if f, ok := receipt.frames[h]; ok {
								found = true
								if _, r, _, e := WriteZstdSeekableRevision(ctx, bytes.NewReader(raw), io.Discard, opts, bytes.NewReader(old[:f.off+int64(f.size)-1]), receipt, ZstdSeekableRevisionOptions{}); e == nil || r != nil {
									t.Fatal("truncated prior")
								}
								old[f.off] ^= 1
								if _, r, _, e := WriteZstdSeekableRevision(ctx, bytes.NewReader(raw), io.Discard, opts, bytes.NewReader(old), receipt, ZstdSeekableRevisionOptions{}); e == nil || r != nil {
									t.Fatal("corrupt prior")
								}
								break
							}
						}
						if !found {
							t.Fatal("no reused control")
						}
					}
					prior.Close()
				}
				dest := filepath.Join(out, archive+"-file-reuse.zst")
				if e = os.WriteFile(dest, newwire.Bytes(), 0600); e != nil {
					t.Fatal(e)
				}
				if fixed {
					if e = os.WriteFile(filepath.Join(dir, archive+".raw"), raw, 0600); e != nil {
						t.Fatal(e)
					}
				}
				prior, e = os.Open(dest)
				if e != nil {
					t.Fatal(e)
				}
				receipt = next
				reports = append(reports, ref5352{archive, got.Frames, got.EncodedSHA256, fixed, stats.ReusedFrames, stats.PreviousReadBytes})
				t.Logf("%s exact frames%d reused%d previous read%d receipt entries%d", archive, got.Frames, stats.ReusedFrames, stats.PreviousReadBytes, stats.ReceiptEntries)
			}
			if prior != nil {
				prior.Close()
			}
		}
	}
	b, e = json.MarshalIndent(reports, "", "  ")
	if e != nil {
		t.Fatal(e)
	}
	if e = os.WriteFile(filepath.Join(out, "reuse.json"), append(b, '\n'), 0600); e != nil {
		t.Fatal(e)
	}
}
func TestSeekableRevisionControls5352(t *testing.T) {
	ctx := context.Background()
	raw := bytes.Repeat([]byte("same native frame \x00 proof"), 4096)
	var a bytes.Buffer
	info, rec, _, e := WriteZstdSeekableRevision(ctx, bytes.NewReader(raw), &a, ZstdSeekableWriteOptions{}, nil, nil, ZstdSeekableRevisionOptions{})
	if e != nil || rec == nil {
		t.Fatal(e)
	}
	var wg sync.WaitGroup
	for i := 0; i < 2; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			var b bytes.Buffer
			v, r, stats, e := WriteZstdSeekableRevision(ctx, bytes.NewReader(raw), &b, ZstdSeekableWriteOptions{}, bytes.NewReader(a.Bytes()), rec, ZstdSeekableRevisionOptions{})
			if e != nil || r == nil || v != info || !bytes.Equal(a.Bytes(), b.Bytes()) || stats.ReusedFrames != info.Frames {
				t.Error("immutable receipt concurrent reuse", e)
			}
		}()
	}
	wg.Wait()
	if got, r, _, e := WriteZstdSeekableRevision(ctx, bytes.NewReader(raw), short5352{}, ZstdSeekableWriteOptions{}, nil, nil, ZstdSeekableRevisionOptions{}); e == nil || r != nil || got != (ZstdSeekableWriteInfo{}) {
		t.Fatal("no receipt on partial writer")
	}
	cancel, stop := context.WithCancel(ctx)
	stop()
	if _, r, _, e := WriteZstdSeekableRevision(cancel, bytes.NewReader(raw), io.Discard, ZstdSeekableWriteOptions{}, nil, nil, ZstdSeekableRevisionOptions{}); e == nil || r != nil {
		t.Fatal("cancelled receipt")
	}
	if _, r, _, e := WriteZstdSeekableRevision(ctx, bytes.NewReader(raw), io.Discard, ZstdSeekableWriteOptions{}, nil, nil, ZstdSeekableRevisionOptions{MaxReceiptEntries: -1}); e == nil || r != nil {
		t.Fatal("negative budget")
	}
	// Native FileTree revision wrapper, one real source file overwritten then removed.
	src := os.Getenv("ZS_SOURCE5288")
	stage := t.TempDir()
	db := t.TempDir()
	s, e := OpenStore(db)
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	root, e := s.FileTreeCreate()
	if e != nil {
		t.Fatal(e)
	}
	var originalGen uint64
	var originalBytes []byte
	var receipt *ZstdSeekableFrameReceipt
	var previous []byte
	for i := 0; i < 2; i++ {
		raw, e := os.ReadFile(filepath.Join(src, fmt.Sprintf("photo-r%d.raw", i)))
		if e != nil {
			t.Fatal(e)
		}
		if e = os.WriteFile(filepath.Join(stage, "photo.raw"), raw, 0600); e != nil {
			t.Fatal(e)
		}
		w, e := s.FileTreeOpen(root.Tree, root.Gen)
		if e != nil {
			t.Fatal(e)
		}
		if _, e = w.SyncDir(stage, "", FileTreeSyncOptions{Checksum: true, NoXattrs: true}); e != nil {
			t.Fatal(e)
		}
		root, e = w.Commit()
		if e != nil {
			t.Fatal(e)
		}
		w.Close()
		var dest bytes.Buffer
		var p io.ReaderAt
		if previous != nil {
			p = bytes.NewReader(previous)
		}
		info, next, stats, e := s.FileTreeWriteZstdSeekableRevision(ctx, root.Tree, root.Gen, "photo.raw", &dest, ZstdSeekableWriteOptions{}, p, receipt, ZstdSeekableRevisionOptions{})
		if e != nil || next == nil || info.TreeGeneration != root.Gen || info.TreeCommitment != fmt.Sprintf("%x", root.commit) || info.Stream.PlainSHA256 != fmt.Sprintf("%x", sha256.Sum256(raw)) {
			t.Fatal("pinned revision", e)
		}
		if i == 0 {
			originalGen = root.Gen
			originalBytes = bytes.Clone(dest.Bytes())
		} else if stats.ReusedFrames <= 0 {
			t.Fatal("native revision did not reuse")
		}
		receipt = next
		previous = bytes.Clone(dest.Bytes())
	}
	w, e := s.FileTreeOpen(root.Tree, root.Gen)
	if e != nil {
		t.Fatal(e)
	}
	if e = w.Remove("photo.raw"); e != nil {
		t.Fatal(e)
	}
	head, e := w.Commit()
	if e != nil {
		t.Fatal(e)
	}
	w.Close()
	if _, r, _, e := s.FileTreeWriteZstdSeekableRevision(ctx, head.Tree, head.Gen, "photo.raw", io.Discard, ZstdSeekableWriteOptions{}, nil, nil, ZstdSeekableRevisionOptions{}); e == nil || r != nil {
		t.Fatal("missing new path")
	}
	var b bytes.Buffer
	if _, r, _, e := s.FileTreeWriteZstdSeekableRevision(ctx, root.Tree, originalGen, "photo.raw", &b, ZstdSeekableWriteOptions{}, nil, nil, ZstdSeekableRevisionOptions{}); e != nil || r == nil || !bytes.Equal(b.Bytes(), originalBytes) {
		t.Fatal("old pin", e)
	}
}
