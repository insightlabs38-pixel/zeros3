package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sync/atomic"
	"syscall"
	"testing"
)

var ma4176FooterWidth atomic.Int32

func TestMA4176ParquetFooterComponents(t *testing.T) {
	defer ma4176FooterWidth.Store(0)
	t.Setenv("ZEROS3_CHUNK_CACHE_MIB", "0")
	dataDir := os.Getenv("ZEROS3_MA4162_DIR")
	b, e := os.ReadFile(filepath.Join(dataDir, "manifest.json"))
	mustOK(t, e)
	var fixtures []struct {
		File, Sha256  string
		Size, Columns int
	}
	mustOK(t, json.Unmarshal(b, &fixtures))
	if len(fixtures) != 2 {
		t.Fatal("missing pinned wide fixtures")
	}
	for _, f := range fixtures {
		t.Run(f.File, func(t *testing.T) {
			raw, e := os.ReadFile(filepath.Join(dataDir, "data", f.File))
			mustOK(t, e)
			sum := sha256.Sum256(raw)
			if len(raw) != f.Size || hex.EncodeToString(sum[:]) != f.Sha256 {
				t.Fatal("wrong input")
			}
			parsed, e := repPQOpen(bytes.NewReader(raw), int64(len(raw)), repStructuredParquetLimits())
			mustOK(t, e)
			footer := parsed.FooterOff
			footerLen := int64(len(raw)) - footer
			if footerLen < 32<<10 {
				t.Fatal("footer holdout too small", footerLen)
			}
			for _, width := range []int32{0, -8, 16 << 10, 64 << 10} {
				t.Run(fmt.Sprint(width), func(t *testing.T) {
					ma4176FooterWidth.Store(width)
					d, e := os.MkdirTemp(os.Getenv("ZEROS3_AUDIT_EXT4_TMP"), "footer-")
					mustOK(t, e)
					t.Cleanup(func() { mustOK(t, os.RemoveAll(d)) })
					l := &repLab{t: t, dir: d, mode: repModePrefer, want: map[string][]byte{}}
					l.open()
					t.Cleanup(l.close)
					l.s.rep.hardCodecs.Store(true)
					mustOK(t, l.s.CreateBucket("b"))
					var mount syscall.Statfs_t
					mustOK(t, syscall.Statfs(d, &mount))
					if mount.Type != 0xef53 {
						t.Fatal("actual physical state must be ext4")
					}
					_, blank, _ := ma4118Footprint(t, d)
					l.put(f.File, raw)
					l.offline(func() {})
					l.s.SetAuthorityCache(0)
					l.s.SetWindowCache(0)
					entry, _ := l.manifest(f.File)
					root := repMustRoot(t, l.s, entry.manifestUUID)
					env := &repEnv{Src: l.s.newRepSource(root.Descs, nil), Limits: repProdLimits}
					c, e := env.open(root.Rep)
					mustOK(t, e)
					if c.Rep.Kind != repKindParquet {
						t.Fatal("missing actual typed root")
					}
					wire, e := repSCparquetRecipe(c)
					mustOK(t, e)
					r, e := repPQParseRecipe(wire, repStructuredParquetLimits())
					mustOK(t, e)
					env.Src.(*storeRepSource).close()
					if len(r.Cols) != f.Columns {
						t.Fatal("wrong native wide parse", len(r.Cols))
					}
					var pageOff, pageLen int64
					count := 0
					for _, s := range r.Segs {
						if s.Off >= footer {
							count++
							if width > 0 && s.Total > int64(width) {
								t.Fatal("oversized frame", s.Total, width)
							}
						}
						if pageLen == 0 && s.Kind == repPQSegData {
							pageOff, pageLen = s.Off, min(4096, s.Total)
						}
					}
					wantParts := int64(1)
					if width == -8 {
						wantParts = 2
					} else if width > 0 {
						wantParts = (footerLen + int64(width) - 1) / int64(width)
					}
					if pageLen == 0 || int64(count) != wantParts {
						t.Fatal("bad typed page/footer plan", pageLen, count)
					}
					l.exact("reopen native typed footer")
					signed := gf2SignedReader(t, &authLab{t: t, dir: d, s: l.s})
					before := l.s.rep.rangeReads.Load()
					for _, q := range []struct {
						name   string
						off, n int64
					}{
						{"tail", int64(len(raw)) - 8, 8},
						{"start", footer, 512},
						{"cross", footer + (16 << 10) - 32, 64},
						{"suffix16", int64(len(raw)) - (16 << 10), 16 << 10},
						{"suffix64", int64(len(raw)) - (64 << 10), 64 << 10},
						{"footer-body", footer, footerLen - 8},
						{"footer-whole", footer, footerLen},
						{"typed", pageOff, pageLen},
					} {
						src := l.s.newRepSource(root.Descs, nil)
						env := &repEnv{Src: src, Limits: repProdLimits}
						c, e := env.open(root.Rep)
						mustOK(t, e)
						got, st, e := repSCReadParquetRange(c, q.off, q.n)
						mustOK(t, e)
						src.close()
						if !bytes.Equal(got, raw[q.off:q.off+q.n]) {
							t.Fatal("native range differs", q.name)
						}
						if !bytes.Equal(signed(f.File, int(q.off), int(q.n)), got) {
							t.Fatal("signed range differs", q.name)
						}
						t.Logf("MA4176 source fixture=%s width=%d range=%s n=%d stored=%d components=%+v", f.File, width, q.name, q.n, src.stats.StoredBytes, st)
					}
					if got := l.s.rep.rangeReads.Load() - before; got != 8 {
						t.Fatal("signed ranges did not all choose native representation", got)
					}
					if !bytes.Equal(signed(f.File, 0, 0), raw) {
						t.Fatal("different signed whole")
					}
					regular, blocks, files := ma4118Footprint(t, d)
					t.Logf("MA4176 physical fixture=%s width=%d footer=%d parts=%d regular=%d blocks=%d files=%d", f.File, width, footerLen, count, regular, blocks-blank, files)
				})
			}
			t.Logf("MA4176 exact: %s whole, typed page and footer via native signed range", f.File)
		})
	}
}
