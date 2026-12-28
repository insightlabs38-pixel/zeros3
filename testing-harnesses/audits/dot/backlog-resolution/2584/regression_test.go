package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"testing"
)

func TestBacklogJavaN5Stream2584(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	type row struct {
		Name, Path, SHA, PlainSHA string
		Offset, Plain             int64
	}
	var rows []row
	for _, id := range []string{"2562", "2584"} {
		b, e := os.ReadFile("/tmp/zs-resume/studies/" + id + "/fixtures.json")
		must(e)
		var r []row
		must(json.Unmarshal(b, &r))
		rows = append(rows, r...)
	}
	var totalEncoded, totalPlain int64
	var maxBuffer int
	for _, r := range rows {
		b, e := os.ReadFile(r.Path)
		must(e)
		if fmt.Sprintf("%x", sha256.Sum256(b)) != r.SHA {
			t.Fatal("actual source pin")
		}
		coded := b[r.Offset:]
		got, st, e := javaN5DecodeStream2584(bytes.NewReader(coded), int64(len(coded)), r.Plain)
		must(e)
		if fmt.Sprintf("%x", sha256.Sum256(got)) != r.PlainSHA || st.Bytes != int64(len(coded)) {
			t.Fatal("actual streamed exact", r.Name, st)
		}
		totalEncoded += st.Bytes
		totalPlain += r.Plain
		maxBuffer = max(maxBuffer, st.MaxEncodedBuffer)
		if len(coded) > int(r.Plain)*9/8 && r.Plain > 1<<18 {
			// Real native FileTree source (not an OS-file-only proof).
			s, e := OpenStore(t.TempDir())
			must(e)
			root, e := s.FileTreeCreate()
			must(e)
			w, e := s.FileTreeOpen(root.Tree, root.Gen)
			must(e)
			f, e := w.OpenFile("/producer.lz4", os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0600)
			must(e)
			n, e := f.WriteAt(coded, 0)
			must(e)
			if n != len(coded) {
				t.Fatal("source write")
			}
			must(f.Close())
			root, e = w.Commit()
			must(e)
			must(w.Close())
			s.sealSegments()
			rd, e := s.FileTreeOpenReader(root.Tree, root.Gen)
			must(e)
			ff, e := rd.Open("/producer.lz4")
			must(e)
			native, stats, e := javaN5DecodeStream2584(ff, ff.Info.Size, r.Plain)
			must(e)
			if !bytes.Equal(native, got) {
				t.Fatal("native stream mismatch")
			}
			must(rd.Check())
			must(rd.Close())
			v, e := s.Verify(true)
			must(e)
			if !v.OK() {
				t.Fatal(v.Issues)
			}
			must(s.Close())
			t.Logf("actual native high framing overhead %s logical=%d encoded=%d max compressed scratch=%d reads=%d", r.Name, r.Plain, stats.Bytes, stats.MaxEncodedBuffer, stats.Calls)
		}
	}
	t.Logf("actual Java streams=%d decoded=%d encoded=%d max compressed scratch=%d; exact terminal/headers/checksums", len(rows), totalPlain, totalEncoded, maxBuffer)
}

type n5JavaStreamStats2584 struct {
	Bytes, Calls     int64
	MaxEncodedBuffer int
}

func javaN5DecodeStream2584(r io.ReaderAt, size, want int64) ([]byte, n5JavaStreamStats2584, error) {
	var st n5JavaStreamStats2584
	if want < 0 || want > arrayMaxChunk || size < 21 || size > want+21*(want+1) {
		return nil, st, fmt.Errorf("Java LZ4 stream extent")
	}
	out := make([]byte, want)
	var payload []byte
	var header [21]byte
	var pos, decoded int64
	read := func(b []byte) error {
		n, e := r.ReadAt(b, pos)
		st.Bytes += int64(n)
		st.Calls++
		pos += int64(n)
		if n != len(b) || e != nil {
			return fmt.Errorf("Java LZ4 stream read %d/%d: %v", n, len(b), e)
		}
		return nil
	}
	for pos < size {
		if size-pos < 21 {
			return nil, st, fmt.Errorf("Java LZ4 header extent")
		}
		if e := read(header[:]); e != nil {
			return nil, st, e
		}
		if string(header[:8]) != "LZ4Block" {
			return nil, st, fmt.Errorf("Java LZ4 header")
		}
		tag := header[8]
		method := tag & 0xf0
		coded, plain, checksum := int64(binary.LittleEndian.Uint32(header[9:])), int64(binary.LittleEndian.Uint32(header[13:])), binary.LittleEndian.Uint32(header[17:])
		if method != 0x10 && method != 0x20 {
			return nil, st, fmt.Errorf("Java LZ4 method")
		}
		if coded == 0 && plain == 0 {
			if method != 0x10 || checksum != 0 || pos != size || decoded != want {
				return nil, st, fmt.Errorf("Java LZ4 terminal")
			}
			return out, st, nil
		}
		if coded <= 0 || plain <= 0 || plain > int64(1)<<(10+uint(tag&15)) || plain > want-decoded || coded > size-pos || method == 0x10 && coded != plain || method == 0x20 && coded >= plain {
			return nil, st, fmt.Errorf("Java LZ4 block geometry")
		}
		target := out[decoded : decoded+plain]
		if method == 0x10 {
			if e := read(target); e != nil {
				return nil, st, e
			}
		} else {
			if cap(payload) < int(coded) {
				payload = make([]byte, coded)
			} else {
				payload = payload[:coded]
			}
			st.MaxEncodedBuffer = max(st.MaxEncodedBuffer, len(payload))
			if e := read(payload); e != nil {
				return nil, st, e
			}
			b, _, e := hcLz4z3Decode(payload, int(plain), hcLz4z3Limits{MaxDecoded: int(plain)})
			if e != nil || int64(len(b)) != plain {
				return nil, st, fmt.Errorf("Java LZ4 block decode: %v", e)
			}
			copy(target, b)
		}
		if hcLz4z3XXH32(target, 0x9747b28c)&0x0fffffff != checksum {
			return nil, st, fmt.Errorf("Java LZ4 checksum")
		}
		decoded += plain
	}
	return nil, st, fmt.Errorf("Java LZ4 missing terminal")
}
