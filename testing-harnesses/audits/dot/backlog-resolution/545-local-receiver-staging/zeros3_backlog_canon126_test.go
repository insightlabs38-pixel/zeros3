package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"io"
	"math/rand/v2"
	"os"
	"path/filepath"
	"testing"
	"time"
)

type canon126Chunk struct {
	id [32]byte
	n  int
}

func canon126Chunks(t *testing.T, b []byte, all map[[32]byte][]byte) []canon126Chunk {
	t.Helper()
	ch := newCDCChunker(bytes.NewReader(b))
	defer ch.release()
	var out []canon126Chunk
	for {
		p, e := ch.nextView()
		if e == io.EOF {
			break
		}
		if e != nil {
			t.Fatal(e)
		}
		h := sha256.Sum256(p)
		if _, ok := all[h]; !ok {
			all[h] = bytes.Clone(p)
		}
		out = append(out, canon126Chunk{h, len(p)})
	}
	return out
}
func canon126Pack(t *testing.T, s *Store, all map[[32]byte][]byte, num bool) (map[[32]byte][]byte, int64, [256]int, time.Duration, time.Duration) {
	t.Helper()
	comp := newPackCompressor()
	comp.static = true
	comp.num = num
	b, e := s.newPackBuilder(tierHot, comp, len(all))
	if e != nil {
		t.Fatal(e)
	}
	at, cpu := time.Now(), heat93CPU()
	for _, id := range sortedSHAKeys(all) {
		b.Add(id, all[id])
	}
	path, _, e := b.Finish()
	if e != nil {
		t.Fatal(e)
	}
	defer os.Remove(path)
	ec := heat93CPU() - cpu
	_ = at
	info, entries, e := verifyPackFile(path)
	if e != nil {
		t.Fatal(e)
	}
	st := &packState{packs: []packInfo{info}}
	var h packHandles
	defer h.close()
	re := map[[32]byte][]byte{}
	var modes [256]int
	at, cpu = time.Now(), heat93CPU()
	for _, p := range entries {
		modes[p.codec]++
		got, e := st.readPackedH(p.sha, packLoc{pack: 0, tier: tierHot, codec: p.codec, stored: p.stored, logical: p.logical, off: p.off}, &h)
		if e != nil || !bytes.Equal(got, all[p.sha]) {
			t.Fatalf("native record replay %x: %v", p.sha, e)
		}
		re[p.sha] = bytes.Clone(got)
	}
	if len(re) != len(all) {
		t.Fatal("record count")
	}
	return re, info.size, modes, ec, heat93CPU() - cpu
}
func canon126Join(t *testing.T, chunks []canon126Chunk, re map[[32]byte][]byte) []byte {
	t.Helper()
	var out []byte
	for _, c := range chunks {
		p := re[c.id]
		if len(p) != c.n || sha256.Sum256(p) != c.id {
			t.Fatal("chunk proof")
		}
		out = append(out, p...)
	}
	return out
}
func canon126Directory(c []canon126Chunk, sha [32]byte) []byte {
	b := append([]byte("C126"), sha[:]...)
	b = binary.AppendUvarint(b, uint64(len(c)))
	for _, p := range c {
		b = append(b, p.id[:]...)
		b = binary.AppendUvarint(b, uint64(p.n))
	}
	return b
}
func TestBacklogCanon126(t *testing.T) {
	root := os.Getenv("ZEROS3_CANON126_ROOT")
	files, e := filepath.Glob(filepath.Join(root, "*"))
	if e != nil || len(files) < 3 {
		t.Fatal(e)
	}
	for _, p := range files {
		t.Run(filepath.Base(p), func(t *testing.T) {
			data, e := os.ReadFile(p)
			if e != nil {
				t.Fatal(e)
			}
			sum := sha256.Sum256(data)
			s, e := OpenStore(t.TempDir())
			if e != nil {
				t.Fatal(e)
			}
			defer s.Close()
			// Physical raw archive pack, identical CDC record set in both codec arms.
			raw := map[[32]byte][]byte{}
			rs := canon126Chunks(t, data, raw)
			for _, num := range []bool{false, true} {
				re, sz, m, ec, dc := canon126Pack(t, s, raw, num)
				if !bytes.Equal(canon126Join(t, rs, re), data) {
					t.Fatal("raw archive replay")
				}
				t.Logf("raw num=%v input=%d pack=%d index=%d total=%d numeric=%d encodeCPU=%s decodeCPU=%s SHA=%x", num, len(data), sz, len(canon126Directory(rs, sum)), sz+int64(len(canon126Directory(rs, sum))), m[packCodecNum], ec, dc, sum)
			}
			man := manifestV1{ManifestUUID: "canon126", ObjectSHA256: hex.EncodeToString(sum[:]), TotalLength: int64(len(data))}
			mem := map[[32]byte][]byte{}
			at, cpu := time.Now(), heat93CPU()
			rt, c, e := s.repConstructCanon(man, bytes.NewReader(data), 0, mem, false)
			if e != nil {
				t.Logf("canonical native refused: %v CPU=%s wall=%s", e, heat93CPU()-cpu, time.Since(at))
				return
			}
			defer c.close()
			analysisCPU := heat93CPU() - cpu
			plain := make([]byte, c.Size)
			n, e := c.File.ReadAt(plain, 0)
			if n != len(plain) || (e != nil && e != io.EOF) || sha256.Sum256(plain) != c.SHA {
				t.Fatal("canonical decoded body")
			}
			components := len(mem)
			cs := canon126Chunks(t, plain, mem)
			rootBytes, e := rt.marshal()
			if e != nil {
				t.Fatal(e)
			}
			dir := canon126Directory(cs, c.SHA)
			rootRead, e := unmarshalRepRoot(rootBytes)
			if e != nil {
				t.Fatal(e)
			}
			for _, num := range []bool{false, true} {
				re, sz, m, ec, dc := canon126Pack(t, s, mem, num)
				body := canon126Join(t, cs, re)
				if !bytes.Equal(body, plain) {
					t.Fatal("canonical packed plaintext")
				}
				source := s.newRepSource(rootRead.Descs, nil)
				source.mem = re
				env := &repEnv{Src: source, Limits: repProdLimits, Body: func(id [32]byte, z int64) (io.ReaderAt, error) {
					if id != c.SHA || z != int64(len(body)) {
						return nil, errRepMissing
					}
					return bytes.NewReader(body), nil
				}}
				at, cpu = time.Now(), heat93CPU()
				n, h, e := env.reconstruct(rootRead.Rep, io.Discard)
				if e != nil || n != int64(len(data)) || h != sum {
					t.Fatalf("exact original container proof %v", e)
				}
				proof := heat93CPU() - cpu
				rng := rand.New(rand.NewPCG(126, 2))
				at, cpu = time.Now(), heat93CPU()
				for range 8 {
					off := rng.Int64N(int64(len(data)) - 4096 + 1)
					call, e := env.open(rootRead.Rep)
					if e != nil {
						t.Fatal(e)
					}
					read, e := repRangeReader(call, off, 4096)
					if e != nil {
						t.Fatal(e)
					}
					var out bytes.Buffer
					if e = read(&out); e != nil || !bytes.Equal(out.Bytes(), data[off:off+4096]) {
						t.Fatalf("exact selected archive bytes %v", e)
					}
				}
				t.Logf("canon num=%v input=%d plaintext=%d components=%d combined_records=%d pack=%d root=%d body_index=%d total=%d numeric=%d static=%d analysisCPU=%s encodeCPU=%s decodeCPU=%s proofCPU=%s rangeCPU=%s inputSHA=%x plainSHA=%x", num, len(data), len(plain), components, len(mem), sz, len(rootBytes), len(dir), sz+int64(len(rootBytes)+len(dir)), m[packCodecNum], m[packCodecStatic], analysisCPU, ec, dc, proof, heat93CPU()-cpu, sum, c.SHA)
			}
		})
	}
}
