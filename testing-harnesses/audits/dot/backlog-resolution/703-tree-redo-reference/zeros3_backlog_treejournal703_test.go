package main

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"hash/crc32"
	"io"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"
)

type tree703Op struct {
	Seq      int
	Kind     string
	Path, To string
	Off      int64
	Data     []byte
}

func tree703Frame(o tree703Op) []byte {
	// Binary test record; not a native on-disk format.
	p := binary.LittleEndian.AppendUint64(nil, uint64(o.Seq))
	if o.Kind == "rename" {
		p = append(p, 1)
	} else {
		p = append(p, 0)
	}
	p = binary.LittleEndian.AppendUint64(p, uint64(o.Off))
	p = binary.LittleEndian.AppendUint32(p, uint32(len(o.Path)))
	p = binary.LittleEndian.AppendUint32(p, uint32(len(o.To)))
	p = binary.LittleEndian.AppendUint32(p, uint32(len(o.Data)))
	p = append(p, []byte(o.Path)...)
	p = append(p, []byte(o.To)...)
	p = append(p, o.Data...)
	f := binary.LittleEndian.AppendUint32(nil, uint32(len(p)))
	f = binary.LittleEndian.AppendUint32(f, crc32.Checksum(p, castagnoliTable))
	return append(f, p...)
}
func tree703Read(t *testing.T, b []byte, header []byte) []tree703Op {
	t.Helper()
	if len(b) < len(header) || !bytes.Equal(b[:len(header)], header) {
		t.Fatal("owned journal base identity")
	}
	var out []tree703Op
	b = b[len(header):]
	for len(b) > 0 {
		if len(b) < 8 {
			t.Fatal("frame")
		}
		n := int(binary.LittleEndian.Uint32(b))
		c := binary.LittleEndian.Uint32(b[4:])
		b = b[8:]
		if n < 29 || n > len(b) {
			t.Fatal("frame length")
		}
		p := b[:n]
		b = b[n:]
		if crc32.Checksum(p, castagnoliTable) != c {
			t.Fatal("frame crc")
		}
		seq := int(binary.LittleEndian.Uint64(p))
		kind := "write"
		if p[8] == 1 {
			kind = "rename"
		}
		off := int64(binary.LittleEndian.Uint64(p[9:]))
		a, z, d := int(binary.LittleEndian.Uint32(p[17:])), int(binary.LittleEndian.Uint32(p[21:])), int(binary.LittleEndian.Uint32(p[25:]))
		p = p[29:]
		if a+z+d != len(p) || seq != len(out)+1 {
			t.Fatal("record geometry")
		}
		out = append(out, tree703Op{seq, kind, string(p[:a]), string(p[a : a+z]), off, bytes.Clone(p[a+z:])})
	}
	return out
}
func tree703Apply(t *testing.T, w *FileTree, o tree703Op) {
	t.Helper()
	if o.Kind == "rename" {
		if e := w.Rename(o.Path, o.To); e != nil {
			t.Fatal(e)
		}
		return
	}
	f, e := w.OpenFile(o.Path, os.O_RDWR, 0600)
	if e != nil {
		t.Fatal(e)
	}
	n, e := f.WriteAt(o.Data, o.Off)
	if e != nil || n != len(o.Data) {
		t.Fatal(n, e)
	}
	if e = f.Close(); e != nil {
		t.Fatal(e)
	}
}
func tree703ReadRoot(t *testing.T, s *Store, r *FileTreeRoot, name string, want []byte) {
	t.Helper()
	rd, e := s.FileTreeOpenReader(r.Tree, r.Gen)
	if e != nil {
		t.Fatal(e)
	}
	defer rd.Close()
	f, e := rd.Open(name)
	if e != nil {
		t.Fatal(e)
	}
	got := make([]byte, len(want))
	n, e := f.ReadAt(got, 0)
	if e != nil && e != io.EOF || n != len(want) || !bytes.Equal(got, want) {
		t.Fatal("exact persisted tree", name, n, e)
	}
}
func TestBacklogNativeTreeJournal703(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_703_ROOT")
	raw, e := os.ReadFile(filepath.Join(root, "wholetrace47/corpus/f6020da0439d4ae0cfb017bd66b943afba88cefd.go.txt"))
	if e != nil || len(raw) < 2<<20 {
		t.Fatal(e)
	}
	original := bytes.Clone(raw[:1<<20])
	want := bytes.Clone(original)
	var ops []tree703Op
	name := "body"
	for i := 0; i < 64; i++ {
		o := tree703Op{Seq: i + 1, Kind: "write", Path: name}
		if i%8 == 7 {
			o.Kind = "rename"
			o.To = "renamed"
			if name == "renamed" {
				o.To = "body"
			}
			name = o.To
		} else {
			pos := i * 6719 % (len(want) - 4096)
			from := (i + 1000) * 2903 % (len(raw) - 4096)
			o.Off = int64(pos)
			o.Data = bytes.Clone(raw[from : from+4096])
			copy(want[pos:pos+4096], o.Data)
		}
		ops = append(ops, o)
	}
	for _, medium := range []string{"tmpfs", "ext4"} {
		for _, redo := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/redo=%v", medium, redo), func(t *testing.T) {
				var dir string
				if medium == "tmpfs" {
					dir = t.TempDir()
				} else {
					dir, e = os.MkdirTemp(root, "treejournal703-owned-")
					if e != nil {
						t.Fatal(e)
					}
					defer os.RemoveAll(dir)
				}
				store := filepath.Join(dir, "store")
				s, e := OpenStore(store)
				if e != nil {
					t.Fatal(e)
				}
				defer func() { s.Close() }()
				w, e := s.fileTreeNew()
				if e != nil {
					t.Fatal(e)
				}
				h, e := w.OpenFile("body", os.O_CREATE|os.O_RDWR, 0600)
				if e != nil {
					t.Fatal(e)
				}
				if n, e := h.WriteAt(original, 0); e != nil || n != len(original) {
					t.Fatal(n, e)
				}
				if e = h.Close(); e != nil {
					t.Fatal(e)
				}
				base, e := w.Commit()
				if e != nil {
					t.Fatal(e)
				}
				var journal *os.File
				var header []byte
				var logBytes int64
				path := filepath.Join(dir, "test-only-redo")
				if redo {
					commit := base.Commitment()
					header, e = json.Marshal(map[string]any{"tree": base.Tree, "gen": base.Gen, "commitment": fmt.Sprintf("%x", commit), "reference": 1})
					if e != nil {
						t.Fatal(e)
					}
					header = append(header, '\n')
					journal, e = os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY|os.O_APPEND, 0600)
					if e != nil {
						t.Fatal(e)
					}
					if _, e = journal.Write(header); e != nil {
						t.Fatal(e)
					}
					if e = journal.Sync(); e != nil {
						t.Fatal(e)
					}
					if e = syncDir(dir); e != nil {
						t.Fatal(e)
					}
					logBytes = int64(len(header))
				}
				var walls []time.Duration
				var blocks, nodes, roots int64
				var recovery, finalize time.Duration
				var final *FileTreeRoot
				for i, o := range ops {
					at := time.Now()
					tree703Apply(t, w, o)
					if redo {
						frame := tree703Frame(o)
						if n, e := journal.Write(frame); e != nil || n != len(frame) {
							t.Fatal(e, n)
						}
						if e = journal.Sync(); e != nil {
							t.Fatal(e)
						}
						logBytes += int64(len(frame))
					} else {
						final, e = w.Commit()
						if e != nil {
							t.Fatal(e)
						}
						st := w.LastCommit()
						blocks += st.BlockBytes
						nodes += st.NodeBytes
						roots += st.RootBytes
					}
					walls = append(walls, time.Since(at))
					if redo && i == 31 {
						// Controlled loss of uncommitted writer, not power-loss or arbitrary
						// crash ordering qualification. The base root must remain original.
						if e = journal.Close(); e != nil {
							t.Fatal(e)
						}
						if e = w.Close(); e != nil {
							t.Fatal(e)
						}
						if e = s.Close(); e != nil {
							t.Fatal(e)
						}
						at = time.Now()
						s, e = OpenStore(store)
						if e != nil {
							t.Fatal(e)
						}
						tree703ReadRoot(t, s, base, "body", original)
						journalBytes, e := os.ReadFile(path)
						if e != nil {
							t.Fatal(e)
						}
						replayed := tree703Read(t, journalBytes, header)
						if len(replayed) != 32 {
							t.Fatal("acknowledged count", len(replayed))
						}
						w, e = s.FileTreeOpen(base.Tree, base.Gen)
						if e != nil {
							t.Fatal(e)
						}
						for _, op := range replayed {
							tree703Apply(t, w, op)
						}
						journal, e = os.OpenFile(path, os.O_WRONLY|os.O_APPEND, 0600)
						if e != nil {
							t.Fatal(e)
						}
						recovery = time.Since(at)
					}
				}
				if redo {
					at := time.Now()
					final, e = w.Commit()
					if e != nil {
						t.Fatal(e)
					}
					finalize = time.Since(at)
					st := w.LastCommit()
					blocks, nodes, roots = st.BlockBytes, st.NodeBytes, st.RootBytes
					if e = journal.Close(); e != nil {
						t.Fatal(e)
					}
					b, e := os.ReadFile(path)
					if e != nil || int64(len(b)) != logBytes || len(tree703Read(t, b, header)) != len(ops) {
						t.Fatal("complete durable reference records", e)
					}
				}
				if e = w.Close(); e != nil {
					t.Fatal(e)
				}
				slices.Sort(walls)
				tree703ReadRoot(t, s, final, name, want)
				if v, e := s.Verify(true); e != nil || !v.OK() {
					t.Fatal("native deep", e, v.Issues)
				}
				var total time.Duration
				for _, d := range walls {
					total += d
				}
				t.Logf("treejournal703 medium=%s redo=%v operations=%d ack_p50=%s ack_p95=%s ack_total=%s controlled_replay=%s finalize=%s final_gen=%d log_bytes=%d new_blocks=%d new_nodes=%d roots=%d", medium, redo, len(ops), walls[len(walls)/2], walls[(len(walls)-1)*95/100], total, recovery, finalize, final.Gen, logBytes, blocks, nodes, roots)
			})
		}
	}
}
