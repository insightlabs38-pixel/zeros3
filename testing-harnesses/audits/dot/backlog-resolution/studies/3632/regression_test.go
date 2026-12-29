package main

import (
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestBacklogNativeCompactTranslation3632(t *testing.T) {
	base := "/workspace/scratch/59970b1bf780"
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	root := filepath.Join(base, "zs-dot.xdz0Ui/toolchain/go/src")
	paths, e := filepath.Glob(filepath.Join(root, "cmd/compile/internal/ssa/*.go"))
	must(e)
	var source []byte
	for _, p := range paths {
		b, e := os.ReadFile(p)
		must(e)
		source = append(source, b...)
		if len(source) >= 1<<20 {
			break
		}
	}
	if len(source) < 1<<20 {
		t.Fatal("actual source size", len(source))
	}
	source = source[:1<<20]
	elf, e := os.ReadFile(filepath.Join(base, "zs-bcj-cross3618/gofmt-arm64-a"))
	must(e)
	elf = elf[:1<<20]
	old, e := os.ReadFile(filepath.Join(base, "zs-go126-3572/go/src/net/http/server.go"))
	must(e)
	newer, e := os.ReadFile(filepath.Join(root, "net/http/server.go"))
	must(e)
	gz := func(raw []byte, stride int) []byte {
		var buf bytes.Buffer
		w, e := gzip.NewWriterLevel(&buf, 6)
		must(e)
		w.Name = "current-LR44-actual"
		for i := 0; i < len(raw); i += stride {
			_, e = w.Write(raw[i:min(i+stride, len(raw))])
			must(e)
			if i+stride < len(raw) {
				must(w.Flush())
			}
		}
		must(w.Close())
		return buf.Bytes()
	}
	type profile struct {
		Name         string
		Base, Target []byte
		Stride       int
		Mode         string
	}
	var profiles []profile
	for _, p := range []struct {
		name string
		raw  []byte
	}{{"source", source}, {"elf", elf}} {
		strides := []int{16384, 4096, 1024, 768}
		if p.name == "source" {
			strides = append(strides, 1536, 1408, 1280)
		} else {
			strides = append(strides, 2560)
		}
		for _, stride := range strides {
			profiles = append(profiles, profile{p.name, p.raw, p.raw, stride, "exact"})
		}
	}
	for _, mode := range []string{"exact", "relative", "distance-corrected", "direct"} {
		profiles = append(profiles, profile{"changed-http", old, newer, 4096, mode})
	}
	for _, p := range profiles {
		t.Run(fmt.Sprintf("%s-%d-%s", p.Name, p.Stride, p.Mode), func(t *testing.T) {
			must := func(e error) {
				t.Helper()
				if e != nil {
					t.Fatal(e)
				}
			}
			base, target := gz(p.Base, p.Stride), gz(p.Target, p.Stride)
			data := map[[32]byte][]byte{}
			add := func(b []byte) [32]byte { id := sha256.Sum256(b); data[id] = bytes.Clone(b); return id }
			var parts []repMember
			for off := 0; off < len(base); off += 32768 {
				b := base[off:min(len(base), off+32768)]
				parts = append(parts, repMember{Role: repStored, SHA: add(b), Size: int64(len(b))})
			}
			wire, members, _, e := compileDeflateTranslation(context.Background(), base, target, p.Mode, parts, add)
			hold := p.Name == "elf" && p.Stride <= 1024 || p.Name == "source" && p.Stride == 768
			if hold {
				if e == nil {
					t.Fatal("existing complete record cap exceeded")
				}
				t.Logf("held existing cap for actual %s stride %d", p.Name, p.Stride)
				return
			}
			must(e)
			wantCompact := p.Name == "source" && p.Stride == 1024
			if (wire[4]&translateCompactBit != 0) != wantCompact {
				t.Fatal("automatic fallback decision", p.Name, p.Stride, wire[4])
			}
			plan, e := parseDeflateTranslate(wire)
			must(e)
			record := repObject{Kind: repKindDeflateTranslate, Size: int64(len(target)), Members: members, Recipe: wire}
			body, e := record.marshal()
			must(e)
			if len(body) <= repDirectMax {
				if translateDirectRecordSize(&plan.index, members, len(wire)) != len(body) {
					t.Fatal("exact direct wire accounting", len(body))
				}
			} else {
				if wantCompact || translateDirectRecordSize(&plan.index, members, len(wire)) <= repDirectMax {
					t.Fatal("new compact direct bound or accounting", len(body))
				}
				if legacyOversizeNative3631 != nil {
					legacyOversizeNative3631(t, target, members, body, wire, data)
				}
			}
			fetch := func(id [32]byte) ([]byte, error) {
				b, ok := data[id]
				if !ok || sha256.Sum256(b) != id {
					return nil, fmt.Errorf("member identity")
				}
				return b, nil
			}
			verify := func(plan *deflateTranslatePlan, recipe []byte) {
				out, _, e := plan.read(0, len(target), len(recipe), fetch)
				must(e)
				if !bytes.Equal(out, target) {
					t.Fatal("whole output")
				}
				for _, off := range []int{0, len(target) / 3, len(target) / 2, max(0, len(target)-128)} {
					n := min(128, len(target)-off)
					q, _, e := plan.read(off, n, len(recipe), fetch)
					must(e)
					if !bytes.Equal(q, target[off:off+n]) {
						t.Fatal("selected")
					}
				}
			}
			verify(plan, wire)
			if !wantCompact {
				old, e := json.Marshal(&plan.index)
				must(e)
				exact := binary.LittleEndian.AppendUint32(nil, uint32(plan.baseOffset))
				exact = append(exact, plan.mode)
				exact = append(exact, xdDeflate(old, packPriceLevel)...)
				if !bytes.Equal(exact, wire) {
					t.Fatal("legacy wire changed")
				}
				// Explicit compact reader holdout in all existing program modes. Only
				// automatic writer fallback is new, ordinary admitted legacy unchanged.
				packed := translateCompactPack(&plan.index)
				for _, compressed := range []bool{false, true} {
					alt := binary.LittleEndian.AppendUint32(nil, uint32(plan.baseOffset))
					alt = append(alt, plan.mode|translateCompactBit)
					if compressed {
						alt = append(alt, 1)
						alt = append(alt, xdDeflate(packed, packPriceLevel)...)
					} else {
						alt = append(alt, 0)
						alt = append(alt, packed...)
					}
					if len(alt) > repDirectMax {
						continue
					}
					q, e := parseDeflateTranslate(alt)
					must(e)
					if !reflect.DeepEqual(q.index, plan.index) || q.mode != plan.mode || q.corrected != plan.corrected {
						t.Fatal("compact semantic layout")
					}
					verify(q, alt)
					if !compressed {
						bads := [][]byte{alt[:len(alt)-1], append(bytes.Clone(alt), 0)}
						wrongFlag := bytes.Clone(alt)
						wrongFlag[5] = 2
						bads = append(bads, wrongFlag)
						wrongMode := bytes.Clone(alt)
						wrongMode[4] = translateCompactBit | 3
						bads = append(bads, wrongMode)
						// Local integrity controls: a non-minimal encoding of the first
						// actual metadata number and an otherwise valid truncated field.
						_, width := binary.Uvarint(alt[6:])
						if width > 0 {
							noncanonical := append([]byte(nil), alt[:6+width]...)
							noncanonical[len(noncanonical)-1] |= 128
							noncanonical = append(noncanonical, 0)
							noncanonical = append(noncanonical, alt[6+width:]...)
							bads = append(bads, noncanonical)
						}
						for _, bad := range bads {
							if _, e := parseDeflateTranslate(bad); e == nil {
								t.Fatal("invalid compact metadata accepted")
							}
						}
					}

				}
			}
			t.Logf("actual %s stride=%d mode=%s target=%d frames=%d recipe=%d complete=%d compact=%v exact SHA=%x", p.Name, p.Stride, p.Mode, len(target), len(plan.index.Frames), len(wire), len(body), wantCompact, sha256.Sum256(target))
			if wantCompact {
				over := binary.LittleEndian.AppendUint32(nil, uint32(plan.baseOffset))
				over = append(over, plan.mode|translateCompactBit, 1)
				over = append(over, xdDeflate(make([]byte, (4<<20)+1), packPriceLevel)...)
				if _, e := parseDeflateTranslate(over); e == nil {
					t.Fatal("expanded metadata limit not enforced")
				}
			}
			if wantCompact && l44CompactNative3630 != nil {
				l44CompactNative3630(t, target, members, body, wire, data)
			}
		})
	}
}

var l44CompactNative3630 func(*testing.T, []byte, []repMember, []byte, []byte, map[[32]byte][]byte)

var legacyOversizeNative3631 func(*testing.T, []byte, []repMember, []byte, []byte, map[[32]byte][]byte)
