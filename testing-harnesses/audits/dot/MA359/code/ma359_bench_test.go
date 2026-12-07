package main

import (
	"encoding/binary"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

var ma359IndexSink *remoteReadIndex
var ma359DictSink packDictValue

func BenchmarkMA359ColdIndex(b *testing.B) {
	data := ma355Fixture(b, 0)
	for _, name := range []string{"eager", "factored"} {
		b.Run(name, func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				ri, err := parseRemoteReadIndex(data)
				if err != nil {
					b.Fatal(err)
				}
				if name == "factored" {
					ri.detachRemoteDictionaries359()
				}
				ma359IndexSink = ri
			}
		})
	}
}
func BenchmarkMA359DictionaryMiss(b *testing.B) {
	data := ma355Fixture(b, 0)
	normal, err := parseRemoteReadIndex(data)
	if err != nil {
		b.Fatal(err)
	}
	factored, err := parseRemoteReadIndex(data)
	if err != nil {
		b.Fatal(err)
	}
	factored.detachRemoteDictionaries359()
	if len(factored.witnesses) == 0 {
		b.Fatal("no dictionary witness")
	}
	w := factored.witnesses[0]
	base, _ := normal.find(w.off)
	stub := filepath.Join(b.TempDir(), "stub")
	if err = os.WriteFile(stub, append(make([]byte, packHeaderSize), data...), 0600); err != nil {
		b.Fatal(err)
	}
	fixture, err := os.Open(strings.TrimSuffix(os.Getenv("MA355_NATIVE_SIDECAR"), ".remote") + ".pack")
	if err != nil {
		b.Fatal(err)
	}
	defer fixture.Close()
	info, err := fixture.Stat()
	if err != nil {
		b.Fatal(err)
	}
	var tail [packFooterSize]byte
	if _, err = fixture.ReadAt(tail[:], info.Size()-packFooterSize); err != nil {
		b.Fatal(err)
	}
	count, index := binary.LittleEndian.Uint64(tail[8:16]), binary.LittleEndian.Uint64(tail[16:24])
	var row [packIndexEntrySize]byte
	var ok bool
	for i := uint64(0); i < count; i++ {
		if _, err = fixture.ReadAt(row[:], int64(index+i*packIndexEntrySize)); err != nil {
			b.Fatal(err)
		}
		if binary.LittleEndian.Uint64(row[32:40]) == w.off {
			ok = true
			break
		}
	}
	if !ok {
		b.Fatal("missing fixture dictionary")
	}
	sha := [32]byte(row[:32])
	logical := binary.LittleEndian.Uint32(row[44:48])
	for _, name := range []string{"eager", "factored"} {
		b.Run(name, func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				p := base.data
				if name == "factored" {
					p = factored.dictionaryBytes359(stub, w.off, w.n)
				}
				d, err := decodeNativeDict(p, logical, sha)
				if err != nil {
					b.Fatal(err)
				}
				ma359DictSink = d.value
			}
		})
	}
}
