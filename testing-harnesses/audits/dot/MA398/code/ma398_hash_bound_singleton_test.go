package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"
)

type ma398Closure struct {
	digest [32]byte
	length uint32
}
type ma398Input struct {
	uuid, path string
	sum        [32]byte
	stored     ma398Closure
}

func ma398Parse(id ma398Input, raw []byte) (ma398Closure, error) {
	m, e := parseBundleManifest(id.uuid, raw, id.sum)
	if e != nil {
		return ma398Closure{}, e
	}
	if len(m.Chunks) != 1 {
		return ma398Closure{}, fmt.Errorf("not a singleton closure")
	}
	d, e := decodeHexSHA256(m.Chunks[0].SHA256)
	return ma398Closure{d, uint32(m.Chunks[0].Length)}, e
}

func ma398Read(r ma398Input, raw []byte, compact bool) (ma398Closure, error) {
	if !compact {
		return ma398Parse(r, raw)
	}
	if sha256.Sum256(raw) != r.sum {
		return ma398Closure{}, fmt.Errorf("manifest identity not proved")
	}
	return r.stored, nil
}

func TestMA398HashBoundClosure(t *testing.T) {
	for _, binary := range []bool{false, true} {
		dir := t.TempDir()
		var refs []ma398Input
		var raws [][]byte
		for i := range 8192 {
			uuid := fmt.Sprintf("00000000-0000-7000-8000-%012x", i+1)
			d := sha256.Sum256([]byte(fmt.Sprintf("synthetic immutable chunk %d", i)))
			h := hex.EncodeToString(d[:])
			n := 4096 + int64(i%11)
			m := manifestV1{ManifestFormatVersion: manifestFormatVersion, CDCFormatVersion: cdcFormatVersion, HashAlgorithm: "sha256", ManifestUUID: uuid,
				TotalLength: n, Chunks: []chunkRef{{SHA256: h, Length: n}}, ObjectSHA256: h, ETag: "tag", ContentType: "application/test", Metadata: []metadataKV{}, VersionID: uuid, CreatedAt: time.Unix(398, 0).UTC()}
			var raw []byte
			var e error
			if binary {
				raw, e = encodeBinaryManifest(m)
			} else {
				raw, e = json.Marshal(m)
			}
			if e != nil {
				t.Fatal(binary, e)
			}
			path := filepath.Join(dir, uuid+".json")
			if e = os.WriteFile(path, raw, 0600); e != nil {
				t.Fatal(e)
			}
			r := ma398Input{uuid: uuid, path: path, sum: sha256.Sum256(raw)}
			c, e := ma398Parse(r, raw)
			if e != nil || c.digest != d || int64(c.length) != n {
				t.Fatal(c, e)
			}
			r.stored = c
			refs = append(refs, r)
			raws = append(raws, raw)
		}
		for _, filesystem := range []bool{false, true} {
			for i, compact := range []bool{false, true, true, false, false, true} {
				runtime.GC()
				var a, b runtime.MemStats
				runtime.ReadMemStats(&a)
				start := time.Now()
				for j, r := range refs {
					raw := raws[j]
					if filesystem {
						var e error
						raw, e = os.ReadFile(r.path)
						if e != nil {
							t.Fatal(e)
						}
					}
					c, e := ma398Read(r, raw, compact)
					if c != r.stored || e != nil {
						t.Fatal(binary, filesystem, compact, c, e)
					}
				}
				dur := time.Since(start).Microseconds()
				runtime.ReadMemStats(&b)
				t.Logf("MA398 binary %t fs %t compact %t sample %d entries %d us %d allocated_B %d", binary, filesystem, compact, i, len(refs), dur, b.TotalAlloc-a.TotalAlloc)
			}
		}
		bad := append([]byte(nil), raws[0]...)
		bad[len(bad)/2] ^= 1
		for _, mode := range []bool{false, true} {
			if _, e := ma398Read(refs[0], bad, mode); e == nil {
				t.Fatal("changed stored bytes wrongly accepted", mode)
			}
		}
	}
}
