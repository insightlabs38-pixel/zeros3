package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"testing"
)

func TestBacklogXZEnvelope3576(t *testing.T) {
	var rows []struct {
		Name, Path string
		Raw, Wire  int64
		RawSHA     string `json:"raw_sha"`
		Blocks     []struct{ Offset, Header, Coded int64 }
	}
	b, e := os.ReadFile("/tmp/zs-resume/studies/3559/out/result.json")
	if e != nil {
		t.Fatal(e)
	}
	if e = json.Unmarshal(b, &rows); e != nil {
		t.Fatal(e)
	}
	var extra []struct {
		Name, Path string
		Raw, Wire  int64
		RawSHA     string `json:"raw_sha"`
		Blocks     []struct{ Offset, Header, Coded int64 }
	}
	b, e = os.ReadFile("/tmp/zs-resume/studies/3576/out/producers.json")
	if e != nil {
		t.Fatal(e)
	}
	if e = json.Unmarshal(b, &extra); e != nil {
		t.Fatal(e)
	}
	rows = append(rows, extra...)
	for _, x := range rows {
		f, e := os.Open(x.Path)
		if e != nil {
			t.Fatal(e)
		}
		h := sha256.New()
		q, e := backlogXZEnvelope3576(f, x.Wire, x.Raw, 4<<20, h)
		if e != nil || q.Decoded != x.Raw || q.Blocks != int64(len(x.Blocks)) || fmt.Sprintf("%x", h.Sum(nil)) != x.RawSHA {
			t.Fatal(x.Name, q, e)
		}
		f.Close()
		wire, e := os.ReadFile(x.Path)
		if e != nil {
			t.Fatal(e)
		}
		if _, e := backlogXZEnvelope3576(bytes.NewReader(wire), int64(len(wire)), x.Raw, 4, io.Discard); e == nil {
			t.Fatal("undersized index budget")
		}
		for _, off := range []int64{0, 8, x.Wire - 12, x.Wire - 16} {
			bad := bytes.Clone(wire)
			bad[off] ^= 1
			if _, e := backlogXZEnvelope3576(bytes.NewReader(bad), x.Wire, x.Raw, 4<<20, io.Discard); e == nil {
				t.Fatal("changed stream metadata")
			}
		}
		if _, e := backlogXZEnvelope3576(bytes.NewReader(wire), x.Wire, x.Raw+1, 4<<20, io.Discard); e == nil {
			t.Fatal("wrong decoded size")
		}
		t.Logf("actual %s wire=%d raw=%d blocks=%d window-cap=%d", x.Name, x.Wire, x.Raw, q.Blocks, q.MaxWindow)
	}
}
