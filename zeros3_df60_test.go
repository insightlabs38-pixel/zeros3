package main

// DF60 pipelined-ingest qualification: serial/pipelined parity with known
// spans, MD5 on and off, and the stage-assignment invariants.

import (
	"bytes"
	"crypto/md5"
	"crypto/sha256"
	"slices"
	"testing"
)

type df60RecSink struct{ puts [][32]byte }

func (r *df60RecSink) Put(sum [32]byte, c []byte) error {
	if sha256.Sum256(c) != sum {
		panic("df60: chunk does not match its digest")
	}
	r.puts = append(r.puts, sum)
	return nil
}
func (r *df60RecSink) Flush() error { return nil }
func (r *df60RecSink) Abort()       {}

// TestDF60PipelineKnownSpans: with opt.known naming some chunks (correct
// digests), the pipeline yields the serial result exactly, stages a known
// chunk only when the store lacks it, and every other chunk always; without
// opt.known both paths agree too, under fragmented reads, MD5 on and off.
func TestDF60PipelineKnownSpans(t *testing.T) {
	s, err := OpenStore(t.TempDir())
	mustOK(t, err)
	defer s.Close()
	data := slices.Concat(df57Body(601, 5<<20+777), df57Body(602, 1<<20)[:300000], df57Body(601, 2<<20))
	ref, err := df60Serial(bytes.NewReader(data), false, discardSink{})
	mustOK(t, err)
	present := map[[32]byte]bool{}
	batch := s.newCASBatch()
	var off0 int64
	for i, c := range ref.chunks {
		if sum, _ := decodeHexSHA256(c.SHA256); i%3 != 2 {
			present[sum] = true
			_, err := batch.add(sum, data[off0:off0+c.Length])
			mustOK(t, err)
		}
		off0 += c.Length
	}
	mustOK(t, batch.Flush())
	offs := map[int64]int{}
	var off int64
	for i, c := range ref.chunks {
		offs[off] = i
		off += c.Length
	}
	knownFor := func(every int) func(int64, int64) ([32]byte, bool) {
		return func(o, n int64) ([32]byte, bool) {
			i, ok := offs[o]
			if !ok || i%every != 0 || ref.chunks[i].Length != n {
				return [32]byte{}, false
			}
			sum, err := decodeHexSHA256(ref.chunks[i].SHA256)
			return sum, err == nil
		}
	}
	for _, md := range []bool{true, false} {
		for _, every := range []int{0, 1, 2} {
			for _, frag := range []int{0, 1000, 70001} {
				opt := ingestOptions{size: int64(len(data))}
				if every > 0 {
					opt.known = knownFor(every)
				}
				rec := &df60RecSink{}
				got, err := s.ingestPipelinedTo(&df60Reader{data: data, frag: frag}, md, opt, rec)
				mustOK(t, err)
				want := ref
				if md {
					want.etagMD5 = md5.Sum(data)
				}
				sameIngest(t, "pipelined", got, want)
				if got.objSHA256 != sha256.Sum256(data) || md && got.etagMD5 != md5.Sum(data) || !md && got.etagMD5 != [16]byte{} {
					t.Fatalf("md5=%v every=%d frag=%d: whole-object digests differ", md, every, frag)
				}
				var staged [][32]byte
				for i, c := range ref.chunks {
					sum, _ := decodeHexSHA256(c.SHA256)
					if every == 0 || i%every != 0 || !present[sum] {
						staged = append(staged, sum)
					}
				}
				if !slices.Equal(rec.puts, staged) {
					t.Fatalf("md5=%v every=%d frag=%d: staged %d chunks, want %d", md, every, frag, len(rec.puts), len(staged))
				}
			}
		}
	}
}
