package main

import (
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"hash/crc32"
	"io"
	"os"
	"path/filepath"
	"testing"
)

type zfCodec1943 struct {
	Name          string
	Configuration json.RawMessage
}
type zfMeta1943 struct {
	Shape     []int
	DataType  string `json:"data_type"`
	ChunkGrid struct {
		Name          string
		Configuration struct {
			ChunkShape []int `json:"chunk_shape"`
		}
	} `json:"chunk_grid"`
	ChunkKeyEncoding struct {
		Name          string
		Configuration struct{ Separator string }
	} `json:"chunk_key_encoding"`
	FillValue           float32 `json:"fill_value"`
	Codecs              []zfCodec1943
	ZarrFormat          int               `json:"zarr_format"`
	NodeType            string            `json:"node_type"`
	StorageTransformers []json.RawMessage `json:"storage_transformers"`
}

func zfDecode1943(b []byte, codecs []zfCodec1943, n int) ([]byte, bool, error) {
	if len(codecs) == 0 || codecs[0].Name != "bytes" || len(codecs) > 2 || n < 0 || n > 64<<20 {
		return nil, false, fmt.Errorf("layout unsupported")
	}
	var end struct{ Endian string }
	if e := json.Unmarshal(codecs[0].Configuration, &end); e != nil || (end.Endian != "little" && end.Endian != "big") {
		return nil, false, fmt.Errorf("endian")
	}
	if len(codecs) == 2 {
		switch codecs[1].Name {
		case "gzip":
			r, e := gzip.NewReader(bytes.NewReader(b))
			if e != nil {
				return nil, false, e
			}
			r.Multistream(false)
			v, e := io.ReadAll(io.LimitReader(r, int64(n)+1))
			ce := r.Close()
			if e != nil || ce != nil {
				return nil, false, fmt.Errorf("gzip %v %v", e, ce)
			}
			b = v
		case "zstd":
			var opt struct{ Checksum bool }
			if e := json.Unmarshal(codecs[1].Configuration, &opt); e != nil || opt.Checksum {
				return nil, false, fmt.Errorf("unsupported zstd checksum mode")
			}
			v, e := pqUnzstd(b, n, nil)
			if e != nil {
				return nil, false, e
			}
			b = v
		default:
			return nil, false, fmt.Errorf("unsupported compressor")
		}
	}
	if len(b) != n {
		return nil, false, fmt.Errorf("decoded size %d %d", len(b), n)
	}
	return b, end.Endian == "big", nil
}
func TestBacklogReferenceNativeZarrFacts1943(t *testing.T) {
	ok := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	root := "/tmp/zs-resume/studies/1937/data"
	raw, e := os.ReadFile("/tmp/zs-resume/studies/1939/data/manifest.json")
	ok(e)
	var rows []struct {
		Group, Endian, SHA256, Acc            string
		Index, Offset, Bytes, Nan, Inf, Count int
	}
	ok(json.Unmarshal(raw, &rows))
	expected := map[string]map[int]struct {
		Group, Endian, SHA256, Acc            string
		Index, Offset, Bytes, Nan, Inf, Count int
	}{}
	for _, r := range rows {
		if expected[r.Group] == nil {
			expected[r.Group] = map[int]struct {
				Group, Endian, SHA256, Acc            string
				Index, Offset, Bytes, Nan, Inf, Count int
			}{}
		}
		expected[r.Group][r.Index] = r
	}
	cache := map[[32]byte]zfNorm1943{}
	total := 0
	for _, name := range []string{"t5-zstd-base", "t5-zstd-edit", "t5-shard-edit", "bert-gzip-big", "llama-raw", "bert-shard-control"} {
		t.Run(name, func(t *testing.T) {
			p := filepath.Join(root, name)
			data, e := os.ReadFile(filepath.Join(p, "zarr.json"))
			ok(e)
			var m zfMeta1943
			ok(json.Unmarshal(data, &m))
			if m.ZarrFormat != 3 || m.NodeType != "array" || m.DataType != "float32" || len(m.Shape) != 2 || m.Shape[0] <= 0 || m.Shape[1] <= 0 || m.ChunkGrid.Name != "regular" || m.ChunkKeyEncoding.Name != "default" || m.ChunkKeyEncoding.Configuration.Separator != "/" || len(m.StorageTransformers) != 0 || m.FillValue != 0 || len(m.Codecs) == 0 {
				t.Fatal("unsupported actual metadata")
			}
			outer := m.ChunkGrid.Configuration.ChunkShape
			if len(outer) != 2 || outer[0] <= 0 || outer[1] != m.Shape[1] {
				t.Fatal("actual chunk geometry")
			}
			inner := outer
			codecs := m.Codecs
			sharded := codecs[0].Name == "sharding_indexed"
			ratio := 1
			if sharded {
				// Separate explicit typed codec lists, avoiding any silent unknown codec.
				var c struct {
					ChunkShape    []int `json:"chunk_shape"`
					Codecs        []zfCodec1943
					IndexCodecs   []zfCodec1943 `json:"index_codecs"`
					IndexLocation string        `json:"index_location"`
				}
				ok(json.Unmarshal(codecs[0].Configuration, &c))
				if len(codecs) != 1 || len(c.ChunkShape) != 2 || c.ChunkShape[0] <= 0 || c.ChunkShape[1] != outer[1] || outer[0]%c.ChunkShape[0] != 0 || c.IndexLocation != "end" || len(c.IndexCodecs) != 2 || c.IndexCodecs[0].Name != "bytes" || c.IndexCodecs[1].Name != "crc32c" {
					t.Fatal("index layout")
				}
				var end struct{ Endian string }
				ok(json.Unmarshal(c.IndexCodecs[0].Configuration, &end))
				if end.Endian != "little" {
					t.Fatal("index endian")
				}
				inner, codecs = c.ChunkShape, c.Codecs
				ratio = outer[0] / inner[0]
			}
			if inner[0] <= 0 || inner[1] <= 0 || int64(inner[0])*int64(inner[1])*4 > 64<<20 {
				t.Fatal("bounded actual inner chunk")
			}
			groups, hits, misses, absent := 0, 0, 0, 0
			for i := 0; i < (m.Shape[0]+outer[0]-1)/outer[0]; i++ {
				body, e := os.ReadFile(filepath.Join(p, "c", fmt.Sprint(i), "0"))
				if os.IsNotExist(e) {
					body = nil
				} else {
					ok(e)
				}
				var idx []byte
				limit := len(body)
				if sharded && body != nil {
					n := 16*ratio + 4
					if len(body) < n {
						t.Fatal("short index")
					}
					limit = len(body) - n
					idx = body[limit : len(body)-4]
					if crc32.Checksum(idx, crc32.MakeTable(crc32.Castagnoli)) != binary.LittleEndian.Uint32(body[len(body)-4:]) {
						t.Fatal("index crc")
					}
				}
				for j := 0; j < ratio; j++ {
					ordinal := i*ratio + j
					start := i*outer[0] + j*inner[0]
					valid := min(inner[0], m.Shape[0]-start)
					if valid <= 0 {
						continue
					}
					enc := body
					if sharded && body != nil {
						off, n := binary.LittleEndian.Uint64(idx[j*16:]), binary.LittleEndian.Uint64(idx[j*16+8:])
						if off == ^uint64(0) && n == ^uint64(0) {
							enc = nil
						} else {
							if off > uint64(limit) || n > uint64(limit)-off || n == 0 {
								t.Fatal("range")
							}
							enc = body[off : off+n]
						}
					}
					want, yes := expected[name][ordinal]
					if !yes {
						t.Fatal("expected actual chunk")
					}
					keyData, _ := json.Marshal(struct {
						Codecs  []zfCodec1943
						Inner   []int
						Valid   int
						Missing bool
					}{codecs, inner, valid, enc == nil})
					h := sha256.New()
					h.Write(keyData)
					sum := sha256.Sum256(enc)
					h.Write(sum[:])
					var k [32]byte
					h.Sum(k[:0])
					old, present := cache[k]
					if present {
						hits++
					} else {
						misses++
					}
					var b []byte
					bigEndian := false
					if enc == nil {
						absent++
						b = make([]byte, inner[0]*inner[1]*4)
					} else {
						b, bigEndian, e = zfDecode1943(enc, codecs, inner[0]*inner[1]*4)
						ok(e)
					}
					b = b[:valid*inner[1]*4]
					if len(b) != want.Bytes || fmt.Sprintf("%x", sha256.Sum256(b)) != want.SHA256 {
						t.Fatal("independent actual decoded chunk byte identity", name, ordinal)
					}
					f := zfFixed1943(b, bigEndian)
					if f.integer().Text(16) != want.Acc || f.nan != want.Nan || f.inf != want.Inf {
						t.Fatal("norm exact", name, ordinal)
					}
					if present && f != old {
						t.Fatal("cached norm exact")
					}
					cache[k] = f
					groups++
					total++
				}
			}
			if groups != len(expected[name]) {
				t.Fatal("chunk roster")
			}
			t.Logf("actual native codec and fixed norm name=%s chunks=%d prior_hits=%d new=%d absent=%d independently exact", name, groups, hits, misses, absent)
		})
	}
	if total != 513 {
		t.Fatal("actual chunks", total)
	}
}
