package main

import (
	"bytes"
	"crypto/sha256"
	"debug/elf"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"testing"
	"time"
)

var ma4120Mode int

func TestMA4120ActualFragmentedELF(t *testing.T) {
	defer func() { ma4120Mode = 0 }()
	dir := os.Getenv("ZEROS3_MA4120_DIR")
	if dir == "" {
		t.Fatal("missing read-only release fixture directory")
	}
	pin, e := os.ReadFile(filepath.Join(dir, "manifest.json"))
	mustOK(t, e)
	type row struct {
		File, Repo, Tag, Sha256 string
		ELFSize                 int `json:"elf_size"`
	}
	var list []row
	mustOK(t, json.Unmarshal(pin, &list))
	if len(list) != 4 {
		t.Fatal("wrong release fixture count")
	}
	raws := map[string][]row{}
	for _, r := range list {
		raws[r.Repo] = append(raws[r.Repo], r)
	}
	for _, family := range []string{"BurntSushi/ripgrep", "jqlang/jq"} {
		t.Run(filepath.Base(family), func(t *testing.T) {
			var parsed []*elf.File
			for _, item := range raws[family] {
				raw, e := os.ReadFile(filepath.Join(dir, "data", item.File))
				mustOK(t, e)
				sum := sha256.Sum256(raw)
				if len(raw) != item.ELFSize || hex.EncodeToString(sum[:]) != item.Sha256 {
					t.Fatal("wrong pinned writer output", item.File)
				}
				f, e := elf.NewFile(bytes.NewReader(raw))
				mustOK(t, e)
				defer f.Close()
				if f.Class != elf.ELFCLASS64 || f.Machine != elf.EM_X86_64 {
					t.Fatal("unexpected release class")
				}
				parsed = append(parsed, f)
			}
			if len(parsed) != 2 {
				t.Fatal("expected two actual source versions")
			}
			for _, section := range []string{".text", ".rodata"} {
				t.Run(section, func(t *testing.T) {
					pair := make([][]byte, 2)
					for i, f := range parsed {
						s := f.Section(section)
						if s == nil || s.Size == 0 || s.Size > 16<<20 {
							t.Fatal("missing or unbounded section", section)
						}
						r, e := s.Data()
						mustOK(t, e)
						pair[i] = r[:min(len(r), 4<<20)]
					}
					base := pair[:1]
					src := df16Srcs(base)
					target := pair[1]
					ops := df16Match(t, base, target)
					sum := sha256.Sum256(target)
					literal, copies := 0, 0
					for _, p := range ops {
						if p.base < 0 {
							literal += len(p.lit)
						} else {
							copies++
						}
					}
					opts := xdEncOpts{span: 256 << 10, program: 512 << 10, coding: true, resid: true, demote: true}
					var wanted []byte
					var refs []xdBaseRef
					var copiesLayout [][]xdOp
					reps := 5
					if testRace {
						reps = 1
					}
					for round := range reps {
						for j := range 4 {
							mode := (j + round) % 4
							ma4120Mode = mode
							var a, b runtime.MemStats
							runtime.ReadMemStats(&a)
							now := time.Now()
							blob, br, cl, e := xdEncodeFramed(src, ops, target, sum, opts.span, opts.program, opts)
							ns := time.Since(now).Nanoseconds()
							runtime.ReadMemStats(&b)
							mustOK(t, e)
							if round == 0 && j == 0 {
								wanted, refs, copiesLayout = blob, br, cl
							} else if !bytes.Equal(wanted, blob) || !reflect.DeepEqual(refs, br) || !reflect.DeepEqual(copiesLayout, cl) {
								t.Fatal("changed exact ELF program", mode)
							}
							out, e := df16EngineDecode(blob, base)
							mustOK(t, e)
							if !bytes.Equal(out, target) {
								t.Fatal("target bytes differ")
							}
							t.Logf("MA4120 repo=%s section=%s round=%d mode=%d target=%d literals=%d ops=%d copies=%d ns=%d alloc=%d calls=%d",
								family, section, round, mode, len(target), literal, len(ops), copies, ns, b.TotalAlloc-a.TotalAlloc, b.Mallocs-a.Mallocs)
						}
					}
					t.Logf("MA4120 exact: %s %s original bytes, refs and copies", family, section)
				})
			}
		})
	}
}
