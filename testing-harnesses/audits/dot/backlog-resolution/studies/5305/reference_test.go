package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"testing"
	"zs-local-reference/lease"
)

func must5305(t *testing.T, e error) {
	t.Helper()
	if e != nil {
		t.Fatal(e)
	}
}
func expected5305(specs []lease.Spec) int64 {
	m := map[string]int64{}
	for _, s := range specs {
		for _, p := range s.Parts {
			m[p.Kind+"/"+p.SHA256] = p.Length
		}
	}
	var n int64
	for _, v := range m {
		n += v
	}
	return n
}
func staged5305(t *testing.T, dir string) int64 {
	t.Helper()
	fs, e := os.ReadDir(filepath.Join(dir, "parts"))
	must5305(t, e)
	var n int64
	for _, f := range fs {
		i, e := f.Info()
		must5305(t, e)
		n += i.Size()
	}
	return n
}
func TestBorrowedNativeRecipient5305(t *testing.T) {
	input := os.Getenv("ZS_ARCHIVE_INPUT5305")
	if input == "" {
		t.Fatal("test-owned fixture required")
	}
	b, e := os.ReadFile(filepath.Join(input, "lease-index.json"))
	must5305(t, e)
	var specs []lease.Spec
	must5305(t, json.Unmarshal(b, &specs))
	if len(specs) != 5 {
		t.Fatal("actual fixture count")
	}
	cap := expected5305(specs)
	l := lease.Ledger{Dir: t.TempDir()}
	tokens := make([]uint64, len(specs))
	for i, s := range specs {
		tok, e := l.Reserve(cap, 1, int64(10+i), s)
		must5305(t, e)
		tokens[i] = tok
		for _, p := range s.Parts {
			must5305(t, l.Stage(cap, 1, s, tok, p, filepath.Join(input, p.Kind, p.SHA256)))
		}
		must5305(t, l.Ready(cap, 1, s, tok))
	}
	if staged5305(t, l.Dir) != cap {
		t.Fatal("staging union")
	}
	// No subsequent recipient reads can accidentally fall back to the fixture.
	must5305(t, os.RemoveAll(input))
	if _, e = os.Stat(input); !os.IsNotExist(e) {
		t.Fatal("fixture still present")
	}
	for i, spec := range specs {
		tok := tokens[i]
		now := int64(9 + i)
		until := now + 1
		dstDir := t.TempDir()
		e = l.WithLeaseRead(cap, now, spec, tok, func(read func(lease.Part, io.Writer) error) error {
			must5305(t, l.Expire(cap, until))
			if staged5305(t, l.Dir) != expected5305(specs[i:]) {
				t.Fatal("expired pinned closure lost")
			}
			if e := l.WithLeaseRead(cap, until, spec, tok, func(func(lease.Part, io.Writer) error) error { return nil }); e == nil {
				t.Fatal("new expired borrow")
			}
			get := func(p lease.Part) []byte {
				var b bytes.Buffer
				must5305(t, read(p, &b))
				if int64(b.Len()) != p.Length || fmt.Sprintf("%x", sha256.Sum256(b.Bytes())) != p.SHA256 {
					t.Fatal("part proof")
				}
				return b.Bytes()
			}
			manifest := get(spec.Parts[0])
			mh, e := decodeHexSHA256(spec.ManifestSHA)
			must5305(t, e)
			m, e := parseBundleManifest(spec.Version, manifest, mh)
			must5305(t, e)
			if m.TotalLength != spec.Size || m.ObjectSHA256 != spec.BodySHA {
				t.Fatal("manifest identity")
			}
			records, chunks := []lease.Part{}, []lease.Part{}
			for _, p := range spec.Parts[1:] {
				if p.Kind == "records" {
					records = append(records, p)
				} else if p.Kind == "chunks" {
					chunks = append(chunks, p)
				} else {
					t.Fatal("unexpected part")
				}
			}
			dst, e := OpenStore(dstDir)
			must5305(t, e)
			var full []byte
			if len(records) > 0 {
				wire := append([]byte{}, authXferMagic...)
				wire = binary.AppendUvarint(wire, uint64(len(records)))
				for _, p := range records {
					b := get(p)
					wire = binary.AppendUvarint(wire, uint64(len(b)))
					wire = append(wire, b...)
				}
				wire = binary.AppendUvarint(wire, uint64(len(chunks)))
				for _, p := range chunks {
					b := get(p)
					h, e := hex.DecodeString(p.SHA256)
					must5305(t, e)
					wire = append(wire, h...)
					wire = binary.AppendUvarint(wire, uint64(len(b)))
					wire = append(wire, b...)
				}
				tail := sha256.Sum256(wire)
				wire = append(wire, tail[:]...)
				if fmt.Sprintf("%x", sha256.Sum256(wire)) != spec.WireSHA {
					t.Fatal("native authority stream identity")
				}
				must5305(t, dst.ImportAuthorityClosure(bytes.NewReader(wire)))
				must5305(t, dst.Close())
				dst, e = OpenStore(dstDir)
				must5305(t, e)
				render := func(lo, hi int64) []byte {
					rr, e := dst.authOpenServedFor(m, mh, byteRange{start: lo, end: hi - 1}, false)
					must5305(t, e)
					if rr == nil {
						t.Fatal("authority reader absent")
					}
					defer rr.close()
					var b bytes.Buffer
					for {
						p, e := rr.next()
						b.Write(p)
						if e == io.EOF {
							break
						}
						must5305(t, e)
					}
					return b.Bytes()
				}
				full = render(0, spec.Size)
				for _, lo := range []int64{0, spec.Size / 2, spec.Size - 4096} {
					if !bytes.Equal(render(lo, lo+4096), full[lo:lo+4096]) {
						t.Fatal("native range identity")
					}
				}
				if dst.auth.fallbacks.Load() != 0 {
					t.Fatal("authority fallback")
				}
			} else {
				for _, c := range m.Chunks {
					var found *lease.Part
					for k := range chunks {
						if chunks[k].SHA256 == c.SHA256 && chunks[k].Length == c.Length {
							found = &chunks[k]
							break
						}
					}
					if found == nil {
						t.Fatal("missing ordinary chunk")
					}
					b := get(*found)
					h, e := decodeHexSHA256(c.SHA256)
					must5305(t, e)
					_, e = dst.casWriteSum(h, b)
					must5305(t, e)
					got, e := dst.casRead(h)
					must5305(t, e)
					full = append(full, got...)
				}
			}
			if int64(len(full)) != spec.Size || fmt.Sprintf("%x", sha256.Sum256(full)) != spec.BodySHA {
				t.Fatal("native recovered body commitment")
			}
			must5305(t, dst.Close())
			t.Logf("version=%d records=%d chunks=%d body=%d exact=true expired_pin_payload=%d", i, len(records), len(chunks), len(full), staged5305(t, l.Dir))
			return nil
		})
		must5305(t, e)
		must5305(t, l.Expire(cap, until))
		if staged5305(t, l.Dir) != expected5305(specs[i+1:]) {
			t.Fatal("remaining shared staging invalid")
		}
	}
	if staged5305(t, l.Dir) != 0 {
		t.Fatal("leak")
	}
}
