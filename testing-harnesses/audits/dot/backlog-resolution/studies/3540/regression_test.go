package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"hash/crc32"
	"io"
	"math/rand"
	"os"
	"path/filepath"
	"testing"
)

type androidSparseCountingReader3540 struct {
	r io.ReaderAt
	n int64
}

func (r *androidSparseCountingReader3540) ReadAt(p []byte, o int64) (int, error) {
	n, e := r.r.ReadAt(p, o)
	r.n += int64(n)
	return n, e
}
func TestBacklogNativeAndroidSparse3540(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	type row struct {
		Name, Source  string
		Logical, Wire int64
		RawSHA        string `json:"raw_sha"`
		CRC           bool
		Block         uint32
	}
	type span struct {
		LogicalOffset int64 `json:"logical_offset"`
		LogicalBytes  int64 `json:"logical_bytes"`
	}
	type spanRef struct {
		Name  string
		Spans []span
	}
	var spans []spanRef
	rawSpans, e := os.ReadFile("/tmp/zs-resume/studies/3536/out/result.json")
	must(e)
	must(json.Unmarshal(rawSpans, &spans))
	var refs []row
	b, e := os.ReadFile("/tmp/zs-resume/studies/3535/out/result.json")
	must(e)
	must(json.Unmarshal(b, &refs))
	base := "/workspace/scratch/59970b1bf780/zs-android-sparse3535"
	s, e := OpenStore(t.TempDir())
	must(e)
	defer s.Close()
	count := 0
	for _, x := range refs {
		name := x.Name + "-a.simg"
		if x.CRC {
			name = x.Name + "-strict-fixture.simg"
			bad, e := s.VolumeImportFile(filepath.Join(base, x.Name+"-a.simg"), VolumeGeometry{volDefaultBlock, volDefaultFanout})
			must(e)
			if v, e := s.VolumeOpenAndroidSparse(bad.Volume, bad.Gen, 0, 0); e == nil {
				v.Close()
				t.Fatal("wrong official CRC accepted", x.Name)
			}
		}
		p := filepath.Join(base, name)
		r, e := os.Open(p)
		must(e)
		c := &androidSparseCountingReader3540{r: r}
		v, e := OpenAndroidSparse(c, x.Wire, 0, 0)
		must(e)
		got := v.Info()
		if got.Block != x.Block || got.LogicalBytes != x.Logical || got.WireBytes != x.Wire || got.FullCRC != x.CRC || x.CRC && got.CRCThrough != x.Logical {
			t.Fatal(x.Name, got)
		}
		openRead := c.n
		if openRead > x.Wire+int64(got.Spans)*16+64 {
			t.Fatal("sparse open read amplification", x.Name, openRead, x.Wire)
		}
		src, e := os.Open(x.Source)
		must(e)
		vr, e := s.VolumeImportFile(p, VolumeGeometry{volDefaultBlock, volDefaultFanout})
		must(e)
		av, e := s.VolumeOpenAndroidSparse(vr.Volume, vr.Gen, 0, 0)
		must(e)
		rng := rand.New(rand.NewSource(3540))
		for i := 0; i < 80; i++ {
			off := rng.Int63n(x.Logical)
			n := min(int64(8193), x.Logical-off)
			a, b := make([]byte, n), make([]byte, n)
			k, e := av.ReadAt(a, off)
			must(e)
			j, e := src.ReadAt(b, off)
			must(e)
			if k != j || !bytes.Equal(a, b) {
				t.Fatal("selected content", x.Name, i, off)
			}
		}
		for _, ref := range spans {
			if ref.Name != x.Name {
				continue
			}
			for _, g := range ref.Spans {
				if g.LogicalBytes == 0 {
					continue
				}
				for _, boundary := range []int64{g.LogicalOffset, g.LogicalOffset + g.LogicalBytes} {
					for delta := int64(-3); delta <= 3; delta++ {
						off := boundary + delta
						if off < 0 || off >= x.Logical {
							continue
						}
						n := min(int64(37), x.Logical-off)
						a, b := make([]byte, n), make([]byte, n)
						i, e := av.ReadAt(a, off)
						must(e)
						j, e := src.ReadAt(b, off)
						must(e)
						if i != j || !bytes.Equal(a, b) {
							t.Fatal("actual span boundary", x.Name, off)
						}
					}
				}
			}
		}
		h := sha256.New()
		n, e := io.CopyBuffer(h, io.NewSectionReader(av, 0, av.Size()), make([]byte, 64<<10))
		must(e)
		if n != x.Logical || fmt.Sprintf("%x", h.Sum(nil)) != x.RawSHA {
			t.Fatal("whole content", x.Name)
		}
		if x.Name == "sparse64-crc" {
			prev := c.n
			buf := make([]byte, 8193)
			k, e := v.ReadAt(buf, 10<<20)
			must(e)
			if k != len(buf) || !volIsZero(buf) || c.n != prev {
				t.Fatal("hole read physical I/O", c.n-prev)
			}
		}
		w, e := s.VolumeOpenWriter(vr.Volume, vr.Gen)
		must(e)
		_, e = w.WriteAt([]byte{0}, 0)
		must(e)
		_, e = w.Commit()
		must(e)
		must(w.Close())
		if bad, e := s.VolumeOpenAndroidSparse(vr.Volume, 0, 0, 0); e == nil {
			bad.Close()
			t.Fatal("changed latest source accepted")
		}
		var q [17]byte
		if n, e := av.ReadAt(q[:], x.Logical-17); e != nil || n != 17 {
			t.Fatal("retained source", n, e)
		}
		must(av.Close())
		must(src.Close())
		must(r.Close())
		count++
		t.Logf("actual %s wire=%d logical=%d open reads=%d full CRC=%v spans=%d", x.Name, x.Wire, x.Logical, openRead, got.FullCRC, got.Spans)
	}
	if count != 6 {
		t.Fatal(count)
	}
	// Official independent zlib oracle of a 4 TiB virtual zero projection.
	huge := make([]byte, 28+12+16)
	binary.LittleEndian.PutUint32(huge, 0xed26ff3a)
	binary.LittleEndian.PutUint16(huge[4:], 1)
	binary.LittleEndian.PutUint16(huge[8:], 28)
	binary.LittleEndian.PutUint16(huge[10:], 12)
	binary.LittleEndian.PutUint32(huge[12:], 4096)
	binary.LittleEndian.PutUint32(huge[16:], 1<<30)
	binary.LittleEndian.PutUint32(huge[20:], 2)
	binary.LittleEndian.PutUint16(huge[28:], 0xcac3)
	binary.LittleEndian.PutUint32(huge[32:], 1<<30)
	binary.LittleEndian.PutUint32(huge[36:], 12)
	binary.LittleEndian.PutUint16(huge[40:], 0xcac4)
	binary.LittleEndian.PutUint32(huge[48:], 16)
	binary.LittleEndian.PutUint32(huge[52:], 0xefb5af2e)
	c := &androidSparseCountingReader3540{r: bytes.NewReader(huge)}
	v, e := OpenAndroidSparse(c, int64(len(huge)), 0, 0)
	must(e)
	if v.Size() != 4<<40 || !v.Info().FullCRC || c.n != int64(len(huge)) {
		t.Fatal(v.Info(), c.n)
	}
	q := bytes.Repeat([]byte{1}, 13)
	n, e := v.ReadAt(q, v.Size()-9)
	if e != io.EOF || n != 9 || !volIsZero(q[:9]) || q[9] != 1 {
		t.Fatal("final partial", n, e, q)
	}
	for _, at := range []int{0, 4, 8, 10, 12, 16, 20, 28, 32, 36, 40, 44, 48, 52} {
		a := bytes.Clone(huge)
		a[at] ^= 0x80
		if v, e := OpenAndroidSparse(bytes.NewReader(a), int64(len(a)), 0, 0); e == nil {
			v.Close()
			t.Fatal("invalid control", at)
		}
	}
	// Nonzero header CRC validates even with no CRC records.
	header := bytes.Clone(huge[:40])
	binary.LittleEndian.PutUint32(header[20:], 1)
	binary.LittleEndian.PutUint32(header[24:], 0xefb5af2e)
	v, e = OpenAndroidSparse(bytes.NewReader(header), int64(len(header)), 0, 0)
	must(e)
	if !v.Info().FullCRC {
		t.Fatal("header checksum")
	}
	header[24] ^= 1
	if _, e = OpenAndroidSparse(bytes.NewReader(header), int64(len(header)), 0, 0); e == nil {
		t.Fatal("wrong header checksum")
	}
	// A valid prefix checksum is not a full-image checksum.
	partial := make([]byte, 28+12+16+12)
	copy(partial, huge[:28])
	binary.LittleEndian.PutUint32(partial[16:], 2)
	binary.LittleEndian.PutUint32(partial[20:], 3)
	copy(partial[28:40], huge[28:40])
	binary.LittleEndian.PutUint32(partial[32:], 1)
	copy(partial[40:56], huge[40:56])
	binary.LittleEndian.PutUint32(partial[52:], crc32.ChecksumIEEE(make([]byte, 4096)))
	copy(partial[56:], partial[28:40])
	v, e = OpenAndroidSparse(bytes.NewReader(partial), int64(len(partial)), 0, 0)
	must(e)
	if v.Info().FullCRC || v.Info().CRCThrough != 4096 {
		t.Fatal("prefix checksum overclaim", v.Info())
	}
	z, e := s.Verify(true)
	must(e)
	if !z.OK() {
		t.Fatal(z.Issues)
	}
}
