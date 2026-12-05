package main

import (
	"bytes"
	"errors"
	"io"
	"testing"
)

type shortNilWriter struct{}

func (shortNilWriter) Write(p []byte) (int, error) { return max(0, len(p)-1), nil }

func TestMA84ShortModelIO(t *testing.T) {
	whole, n := ma84ModelFile(t, "gpt2.safetensors")
	file, e := repSTParse(bytes.NewReader(whole), n, repSTOptions{})
	if e != nil {
		t.Fatal(e)
	}
	var item *repSTTensor
	for i := len(file.Tensors) - 1; i >= 0; i-- {
		if file.Tensors[i].Size() > 1 {
			item = &file.Tensors[i]
			break
		}
	}
	if item == nil {
		t.Fatal("fixture does not have nonempty tensor")
	}
	limited := bytes.NewReader(whole[:file.DataStart+item.End-1])
	if _, e = file.ReadTensor(limited, item, 0, item.Size()); !errors.Is(e, io.ErrUnexpectedEOF) {
		t.Fatalf("short tensor: %v", e)
	}
	if e = file.Rebuild(io.Discard, limited); e == nil {
		t.Fatal("incomplete rebuild was reported successful")
	}
	if e = file.Rebuild(shortNilWriter{}, bytes.NewReader(whole)); !errors.Is(e, io.ErrShortWrite) {
		t.Fatalf("short output: %v", e)
	}
	if _, e = repSTParse(bytes.NewReader(whole[:file.DataStart-1]), n, repSTOptions{}); !errors.Is(e, io.ErrUnexpectedEOF) {
		t.Fatalf("short header: %v", e)
	}
	full := bytes.NewReader(whole)
	original, e := file.ReadTensor(full, item, 1, item.Size()-1)
	if e != nil || !bytes.Equal(original, whole[file.DataStart+item.Begin+1:file.DataStart+item.End]) {
		t.Fatal("changed valid tensor")
	}
}
