package main

import (
	"bytes"
	"compress/flate"
	"crypto/sha256"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"testing"
)

func TestLR57NativePrice(t *testing.T) {
	root := os.Getenv("LR57_PRICE")
	fs, e := filepath.Glob(filepath.Join(root, "*", "*", "*.bin"))
	if e != nil || len(fs) == 0 {
		t.Fatal(e)
	}
	c := newPackCompressor()
	for _, f := range fs {
		s := filepath.Dir(f)
		k, n, m := filepath.Base(filepath.Dir(s)), filepath.Base(s), filepath.Base(f)
		payload, e := os.ReadFile(f)
		if e != nil {
			t.Fatal(e)
		}
		var stored, count int
		d := repDesc{Size: int64(len(payload))}
		save := func(v []byte) {
			z, codec := c.encode(v)
			if len(z) != int(packPriceLen(v)) {
				t.Fatal("native price estimate diverged")
			}
			switch codec {
			case packCodecRaw:
				if !bytes.Equal(z, v) {
					t.Fatal("raw")
				}
			case packCodecDeflate:
				r := flate.NewReader(bytes.NewReader(z))
				out, e := io.ReadAll(r)
				r.Close()
				if e != nil || !bytes.Equal(out, v) {
					t.Fatal("deflate", e)
				}
			default:
				t.Fatal("unknown default codec", codec)
			}
			h := sha256.Sum256(v)
			d.Refs = append(d.Refs, repChunkRef{SHA: h, Len: uint32(len(v))})
			count++
			stored += len(z)
			fmt.Printf("chunk\t%s\t%s\t%s\t%x\t%d\n", k, n, m, h, len(z)+packRecordBytes)
		}
		desc := 0
		if len(payload) <= repDirectMax {
			save(payload)
		} else {
			in := newCDCChunker(bytes.NewReader(payload))
			for {
				v, e := in.nextView()
				if e == io.EOF {
					break
				}
				if e != nil {
					t.Fatal(e)
				}
				save(v)
			}
			if e = d.validate(); e != nil {
				t.Fatal(e)
			}
			b := d.appendTo(nil)
			parsed, n, e := parseRepDesc(b)
			if e != nil || n != len(b) || len(parsed.Refs) != count {
				t.Fatal("descriptor")
			}
			desc = 32 + len(b)
		}
		fmt.Printf("price\t%s\t%s\t%s\t%d\t%d\t%d\t%d\t%d\t%d\n", k, n, m, len(payload), stored, count*packRecordBytes, desc, count, stored+count*packRecordBytes+desc)
	}
}
