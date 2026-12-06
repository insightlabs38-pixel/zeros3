package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

func TestLR63Capture(t *testing.T) {
	out := os.Getenv("LR63_OUTPUT")
	for _, path := range ma100Files(t) {
		name := filepath.Base(path)
		src, e := os.ReadFile(path)
		if e != nil {
			t.Fatal(e)
		}
		meta, comps, e := ma100Managed(name, src, t.TempDir(), 0, 12)
		if e != nil {
			t.Fatal(name, e)
		}
		got, e := ma100Decode(name, meta, comps)
		if e != nil || !bytes.Equal(got, src) {
			t.Fatal(name, e)
		}
		n := repCLNumStreams + 1
		var frame, shape []byte
		frame = binary.AppendUvarint(frame, uint64(len(meta)))
		frame = append(frame, meta...)
		frame = binary.AppendUvarint(frame, uint64(len(comps)))
		shape = binary.AppendUvarint(shape, uint64(len(meta)))
		shape = append(shape, meta...)
		shape = binary.AppendUvarint(shape, uint64(len(comps)))
		lanes := make([][]byte, n)
		for _, comp := range comps {
			frame = binary.AppendUvarint(frame, uint64(len(comp)))
			frame = append(frame, comp...)
			payload, streams, e := repIXSplitComp(comp, n-1)
			if e != nil {
				t.Fatal(e)
			}
			for j, v := range append([][]byte{payload}, streams...) {
				shape = binary.AppendUvarint(shape, uint64(len(v)))
				lanes[j] = append(lanes[j], v...)
			}
		}
		pos := make([]int, n)
		for i, want := range comps {
			payload, streams, e := repIXSplitComp(want, n-1)
			if e != nil {
				t.Fatal(e)
			}
			parts := make([][]byte, n)
			for j, v := range append([][]byte{payload}, streams...) {
				parts[j] = lanes[j][pos[j] : pos[j]+len(v)]
				pos[j] += len(v)
			}
			if !bytes.Equal(repIXPackComp(parts[0], parts[1:]), want) {
				t.Fatal(name, i, "component mismatch")
			}
		}
		dir := filepath.Join(out, name)
		if e = os.MkdirAll(dir, 0755); e != nil {
			t.Fatal(e)
		}
		put := func(key string, b []byte) {
			if e = os.WriteFile(filepath.Join(dir, key), b, 0644); e != nil {
				t.Fatal(e)
			}
		}
		put("raw", src)
		put("methods.tsv", lr63Methods(t, src))
		put("packed", frame)
		put("shape", shape)
		for i, v := range lanes {
			put(fmt.Sprintf("lane%02d", i), v)
		}
		t.Logf("capture\t%s\t%d\t%d\t%d\t%d\t%x", name, len(src), len(comps), len(frame), len(shape), sha256.Sum256(src))
	}
}

func lr63Methods(t *testing.T, src []byte) []byte {
	r := bytes.NewReader(src)
	f, e := repCLParse(r, int64(len(src)), repCLLimits{})
	if e != nil {
		t.Fatal(e)
	}
	data := &repCLclrSource{r: r, size: f.Size, lo: -1}
	c, e := repCLnewCtxAt(f, data, 3)
	if e != nil {
		t.Fatal(e)
	}
	c.Marks = repCLderiveMarksAt(c)
	bodies, e := repCLcompactFindBodiesAt(f, data, true)
	if e != nil {
		t.Fatal(e)
	}
	repCLvalidateBodiesAt(f, data, c.HV, bodies)
	if e = c.BuildOwners(); e != nil {
		t.Fatal(e)
	}
	if e = repCLcomputeIdentities(c); e != nil {
		t.Fatal(e)
	}
	var out bytes.Buffer
	for _, b := range bodies {
		if b.Opaque {
			continue
		}
		id := c.id(repCLTMethodDef, b.Row)
		fmt.Fprintf(&out, "%x\t%d\t%d\n", id, b.Body.Off, b.Body.End)
	}
	if c.err != nil || data.err != nil {
		t.Fatal(c.err, data.err)
	}
	return out.Bytes()
}
