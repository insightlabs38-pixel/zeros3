package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestBacklogNativeFASTARecordCodec4114(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	var un struct {
		Shared [][]struct {
			Path, SHA string
			Bytes     int64
		}
	}
	b, e := os.ReadFile("/tmp/zs-resume/studies/4088/out/result.json")
	must(e)
	must(json.Unmarshal(b, &un))
	if len(un.Shared) != 1 || len(un.Shared[0]) != 17 {
		t.Fatal("unmasked fixture")
	}
	var m struct {
		Sources []struct{ Raw, Map struct{ Path, SHA string } }
	}
	b, e = os.ReadFile("/tmp/zs-resume/studies/4094/out/result.json")
	must(e)
	must(json.Unmarshal(b, &m))
	load := func(dir, p string) []byte { b, e := os.ReadFile(filepath.Join(dir, p)); must(e); return b }
	check := func(source, core, side []byte) {
		t.Helper()
		limit := int64(len(source)) + 1
		got, e := EncodeExactFASTARecord(source, limit)
		must(e)
		if core != nil && !bytes.Equal(got.Core, core) || side != nil && !bytes.Equal(got.Case, side) || got.OriginalSHA != sha256.Sum256(source) {
			t.Fatal("independent encoding receipt", len(source), len(got.Core), len(got.Case))
		}
		if sourceDecoded, e := DecodeExactFASTARecord(got.Core, got.Case, got.CoreSHA, got.OriginalSHA, limit); e != nil || !bytes.Equal(sourceDecoded, source) {
			t.Fatal("exact source", e)
		}
		if len(source) > 0 {
			if _, e := EncodeExactFASTARecord(source, int64(len(source))-1); e == nil {
				t.Fatal("encode cap")
			}
			if _, e := DecodeExactFASTARecord(got.Core, got.Case, got.CoreSHA, got.OriginalSHA, int64(len(source))-1); e == nil {
				t.Fatal("decode cap")
			}
		}
		if _, e := DecodeExactFASTARecord(got.Core, got.Case, got.CoreSHA, [32]byte{1}, limit); e == nil {
			t.Fatal("source identity")
		}
		if len(got.Core) > 5 {
			if _, e := DecodeExactFASTARecord(got.Core[:len(got.Core)-1], got.Case, got.CoreSHA, got.OriginalSHA, limit); e == nil {
				t.Fatal("truncation")
			}
		}
	}
	// Independent reference unmasked packed core SHA gives exact canonical
	// bytes, then reencode must reproduce the Python wire without a side plane.
	dir := os.Getenv("ZS4114_UNMASKED")
	for _, f := range un.Shared[0] {
		core := load(dir, f.Path)
		if fmt.Sprintf("%x", sha256.Sum256(core)) != f.SHA {
			t.Fatal("producer core SHA")
		}
		name := strings.TrimSuffix(filepath.Base(f.Path), ".fas")
		var h [32]byte
		decoded, e := hexToRecordSHA4114(name)
		must(e)
		h = decoded
		v, e := DecodeExactFASTARecord(core, nil, h, h, 16<<20)
		must(e)
		check(v, core, []byte{})
	}
	dir = os.Getenv("ZS4114_MASKED")
	for _, q := range m.Sources {
		body := load(dir, q.Raw.Path)
		if fmt.Sprintf("%x", sha256.Sum256(body)) != q.Raw.SHA {
			t.Fatal("actual source")
		}
		raw := bytes.ReplaceAll(body[bytes.IndexByte(body, '\n')+1:], []byte{'\n'}, nil)
		raw = bytes.ReplaceAll(raw, []byte{'\r'}, nil)
		var mv struct{ Core, Case string }
		must(json.Unmarshal(load(dir, q.Map.Path), &mv))
		core := load(dir, "core/"+mv.Core+".fas")
		side := []byte{}
		if mv.Case != "" {
			side = load(dir, "side/"+mv.Case+".case")
		}
		check(raw, core, side)
	}
	check(nil, nil, nil)
	check([]byte("acgTNn-\x00\xff\r\nZz"), nil, nil)
	src, e := os.ReadFile("/tmp/zs-base235/zeros3.go")
	must(e)
	check(src[:128<<10], nil, nil)
	t.Log("17 actual unmasked record bodies and six actual/control case views, independent exact Python core and case bytes plus arbitrary byte controls")
}
func hexToRecordSHA4114(s string) ([32]byte, error) {
	var h [32]byte
	v, e := hex.DecodeString(s)
	if e != nil || len(v) != 32 {
		return h, fmt.Errorf("hash")
	}
	copy(h[:], v)
	return h, nil
}
