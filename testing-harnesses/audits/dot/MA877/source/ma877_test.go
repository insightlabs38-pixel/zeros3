package main

import (
	"bytes"
	"crypto/sha256"
	"os"
 "reflect"
	"strings"
	"testing"
)

func TestMA877NativeSSTCheckedRanges(t *testing.T) {
	for _, name := range []string{"pebble-v7", "rocksdb_lz4hc_small", "wide_plain", "wide_snappy", "rocksdb-zstd", "curl_curl-8_15_0_4096", "curl_curl-8_15_0_16384", "jq_jq-1.7_4096", "jq_jq-1.7_16384", "nginx_release-1.28.0_4096", "nginx_release-1.28.0_16384"} {
		t.Run(name, func(t *testing.T) {
			data, e := os.ReadFile("../data/" + name + ".sst")
			mustOK(t, e)
			l := newAuthLab(t)
			l.s.rep.hardCodecs.Store(true)
			l.put("shape.sst", data)
			man := l.man("shape.sst")
			root, _, e := l.s.repConstructAt(man, nil, nil, 0, true)
			if name == "pebble-v7" {
				if e == nil || !strings.Contains(e.Error(), "pebble table format 7; footer layout unknown") {
					t.Fatalf("existing format guard changed: %v", e)
				}
				return
			}
			mustOK(t, e)
			dig := sha256.Sum256(data)
			mustOK(t, l.s.authPublish(&authRecord{SHA: dig, Size: int64(len(data)), Gen: 1, Form: authFormRep, Root: root, Sketch: make([]uint64, 16)}))
			src := l.s.newRepSource(root.Descs, nil)
			c, e := (&repEnv{Src: src, Limits: repProdLimits}).open(root.Rep)
			mustOK(t, e)
			if c.Rep.Kind != repKindSST {
				t.Fatal("not a native checked SST")
			}
			raw, typed, e := repSCparseSSTRecipe(c)
			mustOK(t, e)
   split,err:=repSSParseRecipeParts(c.Rep.Recipe,c.Rep.Members,repStructuredSSTLimits())
   mustOK(t,err)
   if !reflect.DeepEqual(split,typed) {t.Fatal("separately stored recipe components differ from assembled parse")}

			var positions = []int64{0, 113, int64(len(data)) / 2, int64(len(data)) - 4096, int64(len(data)) - 32, int64(len(data))}
			if typed.Size != int64(len(data)) {
				t.Fatal("size verification changed")
			}
			for _, p := range positions {
				p = min(p, int64(len(data)))
				n := min(int64(4096), int64(len(data))-p)
				var base bytes.Buffer
				get := func(id repSSID) ([]byte, error) { return c.structuredGet(id) }
				x, e := repSSDecodeRange(&base, raw, get, p, n, repStructuredSSTLimits())
				mustOK(t, e)
				got, y, e := repSCReadSSTRange(c, p, n)
				mustOK(t, e)
				if x != y || !bytes.Equal(got, base.Bytes()) || !bytes.Equal(got, data[p:p+n]) {
					t.Fatal("range coverage or accounting changed")
				}
				if n > 0 && !bytes.Equal(l.read("shape.sst", byteRange{p, p + n - 1}), got) {
					t.Fatal("authority route differs")
				}
			}
			src.close()
			l.verifyOK("actual exact SST authority")
			t.Logf("MA877 %s blocks=%d groups=%d root=%x", name, len(typed.Blocks), len(typed.Groups), root.Rep)
		})
	}
}
