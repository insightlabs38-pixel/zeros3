package main

import (
	"bytes"
	"fmt"
	"math/rand"
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

type shape158 struct {
	name   string
	dict   []byte
	model  lzrcModel
	input  []byte
	stream []byte
}

func shapes158(t *testing.T) []shape158 {
	t.Helper()
	root := os.Getenv("MA158_CORPUS")
	get := func(name string) []byte {
		b, e := os.ReadFile(filepath.Join(root, name+".bin"))
		if e != nil {
			t.Fatal(e)
		}
		return b
	}
	text, log, elf, sql := get("OpenStack"), get("Apache"), get("go-exec"), get("held-sqlite")
	r := rand.New(rand.NewSource(158))
	noise := make([]byte, 64<<10)
	r.Read(noise)
	var things []shape158
	for _, d := range []struct {
		name string
		b    []byte
	}{
		{"none", nil}, {"log32", text[:32<<10]}, {"log128", text[32<<10 : 160<<10]},
		{"elf64", elf[:64<<10]}, {"db64", sql[:64<<10]},
		{"repeat", bytes.Repeat([]byte("aabbcdde"), 8192)},
	} {
		var m lzrcModel
		m.reset()
		e := newLZRCEncoder()
		if len(d.b) != 0 {
			decoded := newNativeDict(d.b, nil)
			if decoded == nil {
				t.Fatalf("%s is not a valid compressible fixture", d.name)
			}
			m = *decoded.model
			e.setDict(decoded.data, decoded.model)
		}
		for _, lane := range []struct {
			name string
			x    []byte
		}{
			{"log4", log[23<<10 : 27<<10]}, {"text16", text[80<<10 : 96<<10]},
			{"text64", text[48<<10 : 112<<10]}, {"elf64", elf[20<<10 : 84<<10]},
			{"sql64", sql[30<<10 : 94<<10]}, {"noise64", noise},
			{"repeat64", bytes.Repeat([]byte("aabbcdde"), 8192)},
			{"short", []byte("aabbx")},
		} {
			stream, ok := e.encodeBlock(nil, lane.x, 2*len(lane.x)+128)
			if !ok {
				t.Fatalf("unexpected setup refusal: %s/%s", d.name, lane.name)
			}
			things = append(things, shape158{d.name + "/" + lane.name, d.b, m, lane.x, stream})
		}
	}
	return things
}
func TestMA158VirtualCopy(t *testing.T) {
	k := rand.New(rand.NewSource(1587))
	for i := 0; i < 22000; i++ {
		prefix, pos := k.Intn(96), k.Intn(160)
		if prefix+pos == 0 {
			continue
		}
		dist, n := 1+k.Intn(prefix+pos), 1+k.Intn(273)
		d, out := make([]byte, prefix), make([]byte, pos+n)
		k.Read(d)
		k.Read(out[:pos])
		copyWant := append(bytes.Clone(d), out...)
		for j := range n {
			copyWant[prefix+pos+j] = copyWant[prefix+pos-dist+j]
		}
		lzrcVirtualCopy158(d, out, pos, dist, n)
		if !bytes.Equal(out, copyWant[prefix:]) {
			t.Fatalf("prefix %d pos %d dist %d n %d", prefix, pos, dist, n)
		}
	}
}
func TestMA158DecodeParity(t *testing.T) {
	things := shapes158(t)
	for _, x := range things {
		one, two := x.model, x.model
		win := make([]byte, len(x.dict)+len(x.input))
		copy(win, x.dict)
		dst := make([]byte, len(x.input))
		a := lzrcDecode(win, len(x.dict), x.stream, &one)
		b := lzrcVirtual158(dst, x.dict, x.stream, &two)
		if a != nil || b != nil || !bytes.Equal(win[len(x.dict):], dst) || !bytes.Equal(dst, x.input) || !reflect.DeepEqual(one, two) {
			t.Fatalf("%s parity: old %v new %v", x.name, a, b)
		}
	}
	fmt.Println("MA158PAIR", len(things), "record-streams")
}
