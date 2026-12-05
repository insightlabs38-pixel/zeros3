package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"hash/crc32"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

func ma84Asset(t testing.TB, name string) []byte {
	t.Helper()
	b, e := os.ReadFile(filepath.Join(os.Getenv("MA84_FIXTURES"), name))
	if e != nil {
		t.Fatal(e)
	}
	return b
}
func ma84Store(t testing.TB, data []byte) (root, path string, id [32]byte) {
	t.Helper()
	root = t.TempDir()
	s, e := OpenStore(root)
	if e != nil {
		t.Fatal(e)
	}
	if e = s.Close(); e != nil {
		t.Fatal(e)
	}
	id = sha256.Sum256(data[:len(data)-packFooterSize])
	path = filepath.Join(tierPackDir(root, tierHot), hex.EncodeToString(id[:])+packFileSuffix)
	if e = os.MkdirAll(filepath.Dir(path), 0755); e != nil {
		t.Fatal(e)
	}
	if e = os.WriteFile(path, data, 0600); e != nil {
		t.Fatal(e)
	}
	return
}
func ma84Put(t testing.TB, p string, data []byte) {
	t.Helper()
	if e := os.WriteFile(p, data, 0600); e != nil {
		t.Fatal(e)
	}
}
func ma84Get(t testing.TB, p string) []byte {
	t.Helper()
	b, e := os.ReadFile(p)
	if e != nil {
		t.Fatal(e)
	}
	return b
}
func ma84IO(t testing.TB) [2]int64 {
	t.Helper()
	var result [2]int64
	b, e := os.ReadFile("/proc/self/io")
	if e != nil {
		t.Fatal(e)
	}
	for _, s := range strings.Split(string(b), "\n") {
		k, v, ok := strings.Cut(s, ": ")
		if !ok {
			continue
		}
		j := 0
		if k == "write_bytes" {
			j = 1
		} else if k != "rchar" {
			continue
		}
		result[j], e = strconv.ParseInt(v, 10, 64)
		if e != nil {
			t.Fatal(e)
		}
	}
	return result
}
func TestMA84Install(t *testing.T) {
	data := ma84Asset(t, "auth0.pack")
	parity := ma84Asset(t, "auth0.pack.parity")
	for _, c := range []struct {
		name            string
		offs            []int
		badSide, locked bool
	}{
		{"healthy", nil, false, false}, {"early", []int{277}, false, false}, {"middle", []int{packParityStripe + 1029}, false, false},
		{"late", []int{len(data) - 33}, false, false}, {"double", []int{14, packParityBlock + 15}, false, false},
		{"seal-healthy", nil, true, false}, {"seal-degraded", []int{277}, true, false}, {"active-lock", nil, false, true},
	} {
		t.Run(c.name, func(t *testing.T) {
			root, path, id := ma84Store(t, data)
			original := bytes.Clone(data)
			for _, i := range c.offs {
				original[i] ^= 64
			}
			if len(c.offs) > 0 {
				ma84Put(t, path, original)
			}
			side := parity
			if c.badSide {
				side = bytes.Clone(side)
				side[len(side)-1] ^= 1
			}
			sidePath := filepath.Join(root, "copy.parity")
			ma84Put(t, sidePath, side)
			if c.locked {
				lock, e := acquireStoreLock(root, false)
				if e != nil {
					t.Fatal(e)
				}
				defer lock.release()
			}
			before := ma84IO(t)
			report, e := installPackParity(root, tierHot, id, sidePath)
			after := ma84IO(t)
			t.Logf("install %s input=%d operation_rchar=%d operation_write_bytes=%d restored=%d backup=%v err=%v", c.name, len(data), after[0]-before[0], after[1]-before[1], report.RestoredBlocks, report.BackupPath != "", e)
			fail := c.badSide || c.locked || len(c.offs) > 1
			if (e != nil) != fail {
				t.Fatalf("report=%+v error=%v", report, e)
			}
			if fail {
				if report.BackupPath != "" || !bytes.Equal(ma84Get(t, path), original) {
					t.Fatal("failed install changed the store")
				}
			} else {
				if !bytes.Equal(ma84Get(t, path), data) || report.PackID != hex.EncodeToString(id[:]) || report.RestoredBlocks != len(c.offs) {
					t.Fatal("wrong installed output")
				}
				if len(c.offs) == 0 {
					if report.BackupPath != "" {
						t.Fatal("healthy made backup")
					}
				} else {
					if !bytes.Equal(ma84Get(t, report.BackupPath), original) || report.BackupPath == path {
						t.Fatal("backup did not retain damaged bytes")
					}
				}
				st, e := OpenStore(root)
				if e != nil {
					t.Fatal(e)
				}
				if e = st.Close(); e != nil {
					t.Fatal(e)
				}
			}
			private, e := filepath.Glob(filepath.Join(filepath.Dir(path), ".parity-stage-*"))
			if e != nil || len(private) > 0 {
				t.Fatalf("staging leak: %v %v", private, e)
			}
		})
	}
}
func TestMA84Create(t *testing.T) {
	for i := 0; i < 3; i++ {
		name := fmt.Sprintf("auth%d.pack", i)
		data := ma84Asset(t, name)
		side := ma84Asset(t, name+".parity")
		t.Run(name, func(t *testing.T) {
			for _, fault := range []string{"ok", "payload", "footer", "body-seal", "truncate", "existing"} {
				t.Run(fault, func(t *testing.T) {
					p := bytes.Clone(data)
					d := t.TempDir()
					in := filepath.Join(d, "in")
					out := filepath.Join(d, "out")
					switch fault {
					case "payload":
						p[3*packRecordHeaderSize+200] ^= 1
					case "footer":
						p[len(p)-17] ^= 1
					case "body-seal":
						x := p[len(p)-packFooterSize:]
						x[24] ^= 1
						binary.LittleEndian.PutUint32(x[60:], crc32.Checksum(x[:60], packCRC))
					case "truncate":
						p = p[:len(p)-4]
					case "existing":
						ma84Put(t, out, []byte("sentinel"))
					}
					ma84Put(t, in, p)
					before := ma84IO(t)
					r, e := makePackParity(in, out)
					after := ma84IO(t)
					t.Logf("create %s %s input=%d operation_rchar=%d operation_write_bytes=%d err=%v", name, fault, len(data), after[0]-before[0], after[1]-before[1], e)
					switch fault {
					case "ok":
						if e != nil || r.SidecarBytes != int64(len(side)) || !bytes.Equal(ma84Get(t, out), side) {
							t.Fatalf("wrong sidecar %+v %v", r, e)
						}
					case "existing":
						if e == nil || !bytes.Equal(ma84Get(t, out), []byte("sentinel")) {
							t.Fatal("replaced existing output")
						}
					default:
						if e == nil {
							t.Fatal("invalid pack accepted")
						}
						if _, e = os.Stat(out); !os.IsNotExist(e) {
							t.Fatal("output from invalid pack")
						}
					}
				})
			}
		})
	}
}

func TestMA84SmallInstall(t *testing.T) {
	data := ma84Asset(t, "auth1.pack")
	for _, kind := range []string{"healthy", "damage", "footer-truncated", "healthy-bad-seal"} {
		t.Run(kind, func(t *testing.T) {
			root, path, id := ma84Store(t, data)
			side := ma84Asset(t, "auth1.pack.parity")
			input := bytes.Clone(data)
			restored := 0
			switch kind {
			case "damage":
				input[2*packParityBlock+100] ^= 1
				restored = 1
			case "footer-truncated":
				input = input[:len(input)-20]
				restored = 1
			case "healthy-bad-seal":
				side[len(side)-2] ^= 1
			}
			ma84Put(t, path, input)
			sidepath := filepath.Join(root, "small.parity")
			ma84Put(t, sidepath, side)
			before := ma84IO(t)
			r, e := installPackParity(root, tierHot, id, sidepath)
			after := ma84IO(t)
			t.Logf("small %s read=%d wrote=%d restored=%d err=%v", kind, after[0]-before[0], after[1]-before[1], r.RestoredBlocks, e)
			if kind == "healthy-bad-seal" {
				if e == nil || !bytes.Equal(ma84Get(t, path), input) || r.BackupPath != "" {
					t.Fatal("invalid seal changed pack")
				}
				return
			}
			if e != nil || r.RestoredBlocks != restored || !bytes.Equal(ma84Get(t, path), data) {
				t.Fatalf("failed small install %+v %v", r, e)
			}
			if restored == 1 && !bytes.Equal(ma84Get(t, r.BackupPath), input) {
				t.Fatal("incorrect backup")
			}
		})
	}
}

func TestMA84Compressed(t *testing.T) {
	root := t.TempDir()
	s := &Store{root: root}
	if e := os.MkdirAll(tierTmpDir(root, tierHot), 0755); e != nil {
		t.Fatal(e)
	}
	b, e := s.newPackBuilder(tierHot, newPackCompressor(), 16)
	if e != nil {
		t.Fatal(e)
	}
	defer b.Abort()
	a := ma84Asset(t, "auth0.pack")
	for i := 0; i < 16; i++ {
		p := a[i*512 : (i+1)*512]
		if i%2 == 0 {
			p = bytes.Repeat(p, 128)
		}
		b.Add(sha256.Sum256(p), p)
	}
	input, entries, e := b.Finish()
	if e != nil {
		t.Fatal(e)
	}
	changed := 0
	for _, entry := range entries {
		if entry.codec != packCodecRaw {
			changed++
		}
	}
	if changed < 8 {
		t.Fatal("compressed witness missing")
	}
	side := filepath.Join(root, "sidecar")
	r, e := makePackParity(input, side)
	if e != nil {
		t.Fatal(e)
	}
	wire := ma84Get(t, side)
	t.Logf("compressed receipt records=%d coded=%d pack=%d side=%x", len(entries), changed, r.PackBytes, sha256.Sum256(wire))
}

func BenchmarkMA84Parity(b *testing.B) {
	for _, name := range []string{"auth0.pack", "auth1.pack", "auth2.pack"} {
		b.Run("create-"+name, func(b *testing.B) {
			data := ma84Asset(b, name)
			d := b.TempDir()
			p, out := filepath.Join(d, "input"), filepath.Join(d, "out")
			ma84Put(b, p, data)
			b.ReportAllocs()
			b.ResetTimer()
			for j := 0; j < b.N; j++ {
				if _, e := makePackParity(p, out); e != nil {
					b.Fatal(e)
				}
				b.StopTimer()
				if e := os.Remove(out); e != nil {
					b.Fatal(e)
				}
				b.StartTimer()
			}
		})
	}
	for _, row := range []struct {
		name, fixture string
		damage        int
	}{{"big-healthy", "auth0.pack", -1}, {"big-late", "auth0.pack", 4}, {"small-healthy", "auth1.pack", -1}, {"small-damaged", "auth1.pack", 2}} {
		b.Run("install-"+row.name, func(b *testing.B) {
			data := ma84Asset(b, row.fixture)
			root, path, id := ma84Store(b, data)
			side := filepath.Join(root, "side")
			ma84Put(b, side, ma84Asset(b, row.fixture+".parity"))
			input := bytes.Clone(data)
			if row.damage >= 0 {
				off := row.damage*packParityBlock + 100
				if row.name == "big-late" {
					off = len(input) - 30
				}
				input[off] ^= 1
				ma84Put(b, path, input)
			}
			b.ReportAllocs()
			b.ResetTimer()
			for j := 0; j < b.N; j++ {
				r, e := installPackParity(root, tierHot, id, side)
				if e != nil {
					b.Fatal(e)
				}
				b.StopTimer()
				if row.damage >= 0 {
					if e = os.RemoveAll(filepath.Dir(r.BackupPath)); e != nil {
						b.Fatal(e)
					}
					ma84Put(b, path, input)
				}
				b.StartTimer()
			}
		})
	}
}
