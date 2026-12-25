package main

import (
	"bytes"
	"compress/flate"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"testing"
	"time"
)

// A reference transform only, not a persisted format or native decoder.
func fold273Transpose(raw []byte, before, last uint64) ([]byte, error) {
	var types, seqs, sizes, payload []byte
	prev := before
	_, err := scanRunBlock(raw, before, last, func(r journalRecord) error {
		types = append(types, r.recType)
		seqs = binary.AppendUvarint(seqs, r.seq-prev)
		prev = r.seq
		sizes = binary.AppendUvarint(sizes, uint64(len(r.payload)))
		payload = append(payload, r.payload...)
		return nil
	})
	if err != nil {
		return nil, err
	}
	out := binary.AppendUvarint(nil, uint64(len(types)))
	out = binary.AppendUvarint(out, uint64(len(seqs)))
	out = binary.AppendUvarint(out, uint64(len(sizes)))
	out = append(out, types...)
	out = append(out, seqs...)
	out = append(out, sizes...)
	out = append(out, payload...)
	return out, nil
}
func fold273Restore(trans []byte) ([]byte, error) {
	count, n := binary.Uvarint(trans)
	if n <= 0 {
		return nil, fmt.Errorf("count")
	}
	trans = trans[n:]
	sl, n := binary.Uvarint(trans)
	if n <= 0 {
		return nil, fmt.Errorf("sequence lengths")
	}
	trans = trans[n:]
	pl, n := binary.Uvarint(trans)
	if n <= 0 {
		return nil, fmt.Errorf("payload lengths")
	}
	trans = trans[n:]
	if count > uint64(len(trans)) {
		return nil, fmt.Errorf("count bound")
	}
	typ := trans[:count]
	trans = trans[count:]
	if sl > uint64(len(trans)) {
		return nil, fmt.Errorf("sequence bound")
	}
	seq := trans[:sl]
	trans = trans[sl:]
	if pl > uint64(len(trans)) {
		return nil, fmt.Errorf("sizes bound")
	}
	size := trans[:pl]
	payload := trans[pl:]
	out := make([]byte, 0, len(typ)+len(seq)+len(size)+len(payload))
	for _, ty := range typ {
		d, n := binary.Uvarint(seq)
		if n <= 0 {
			return nil, fmt.Errorf("sequence")
		}
		seq = seq[n:]
		l, n := binary.Uvarint(size)
		if n <= 0 || l > uint64(len(payload)) {
			return nil, fmt.Errorf("size")
		}
		size = size[n:]
		out = append(out, ty)
		out = binary.AppendUvarint(out, d)
		out = binary.AppendUvarint(out, l)
		out = append(out, payload[:l]...)
		payload = payload[l:]
	}
	if len(seq)+len(size)+len(payload) != 0 {
		return nil, fmt.Errorf("trailing columns")
	}
	return out, nil
}
func fold273Compress(raw []byte) ([]byte, error) {
	var b bytes.Buffer
	z, e := flate.NewWriter(&b, sealFlateLevel)
	if e != nil {
		return nil, e
	}
	if _, e = z.Write(raw); e != nil {
		return nil, e
	}
	if e = z.Close(); e != nil {
		return nil, e
	}
	return b.Bytes(), nil
}
func fold273Inflate(raw []byte) ([]byte, error) {
	z := flate.NewReader(bytes.NewReader(raw))
	defer z.Close()
	return io.ReadAll(z)
}

type fold273Block struct {
	raw          []byte
	before, last uint64
}

func TestBacklogFold273Columns(t *testing.T) {
	raw, e := os.ReadFile(filepath.Join(os.Getenv("ZEROS3_BACKLOG_251_ROOT"), "ingest84/corpus/real-cldr-crd-concat"))
	if e != nil {
		t.Fatal(e)
	}
	for _, keys := range []int{16, 512, 4096} {
		t.Run(fmt.Sprint(keys), func(t *testing.T) {
			t.Setenv("ZEROS3_JOURNAL_FOLD", "off")
			s, e := OpenStore(t.TempDir())
			if e != nil {
				t.Fatal(e)
			}
			defer s.Close()
			if e = s.CreateBucket("b"); e != nil {
				t.Fatal(e)
			}
			for i := 0; i < 4096; i++ {
				p := i * 7919 % (len(raw) - 2048)
				if _, e = seal199Put(s, "b", fmt.Sprint(i%keys), raw[p:p+512+i%1024], "application/octet-stream", nil); e != nil {
					t.Fatal(e)
				}
			}
			s.sealSegments()
			if _, e = s.maintainJournalSeal(1); e != nil {
				t.Fatal(e)
			}
			st := s.journal.log.st.Load()
			if st == nil || len(st.segs) == 0 {
				t.Fatal("sealed native rows missing")
			}
			if _, e = s.foldExcess(st); e != nil {
				t.Fatal(e)
			}
			plan, e := s.planFold(st, 0, len(st.segs))
			if e != nil {
				t.Fatal(e)
			}
			prev := st.segs[0].meta.FirstSeq - 1
			block := fold273Block{before: prev}
			var blocks []fold273Block
			flush := func() {
				if len(block.raw) > 0 {
					block.last = prev
					blocks = append(blocks, block)
					block = fold273Block{before: prev}
				}
			}
			var kept int
			e = s.foldScan(st, 0, len(st.segs), func(ord int64, rec journalRecord) error {
				row, ok, e := plan.keep(ord, rec, s.compact2AllowedNow())
				if e != nil || !ok {
					return e
				}
				head := binary.AppendUvarint([]byte{row.recType}, row.seq-prev)
				head = binary.AppendUvarint(head, uint64(len(row.payload)))
				if len(block.raw) > 0 && len(block.raw)+len(head)+len(row.payload) > sealBlockTarget {
					flush()
				}
				block.raw = append(block.raw, head...)
				block.raw = append(block.raw, row.payload...)
				prev = row.seq
				kept++
				return nil
			})
			if e != nil {
				t.Fatal(e)
			}
			flush()
			if len(blocks) == 0 {
				t.Fatal("no retained blocks")
			}
			var sourceBytes, originalBytes, transBytes int
			for _, b := range blocks {
				sourceBytes += len(b.raw)
				x, e := fold273Compress(b.raw)
				if e != nil {
					t.Fatal(e)
				}
				orig, e := fold273Inflate(x)
				if e != nil || !bytes.Equal(orig, b.raw) {
					t.Fatal("stock", e)
				}
				tr, e := fold273Transpose(b.raw, b.before, b.last)
				if e != nil {
					t.Fatal(e)
				}
				y, e := fold273Compress(tr)
				if e != nil {
					t.Fatal(e)
				}
				q, e := fold273Inflate(y)
				if e != nil {
					t.Fatal(e)
				}
				back, e := fold273Restore(q)
				if e != nil || sha256.Sum256(back) != sha256.Sum256(b.raw) || !bytes.Equal(back, b.raw) {
					t.Fatal("exact restore", e)
				}
				end, e := scanRunBlock(back, b.before, b.last, func(journalRecord) error { return nil })
				if e != nil || end != b.last {
					t.Fatal("native scan", end, e)
				}
				originalBytes += len(x)
				transBytes += len(y)
			}
			t.Logf("keys=%d kept=%d blocks=%d canonical=%d original=%d columns=%d (includes headers)", keys, kept, len(blocks), sourceBytes, originalBytes, transBytes)
			for rep := 0; rep < 4; rep++ {
				for j := 0; j < 2; j++ {
					mode := (j + rep) % 2
					at := time.Now()
					var total int
					for i := 0; i < 4; i++ {
						for _, b := range blocks {
							raw := b.raw
							if mode == 1 {
								raw, e = fold273Transpose(raw, b.before, b.last)
								if e != nil {
									t.Fatal(e)
								}
							}
							z, e := fold273Compress(raw)
							if e != nil {
								t.Fatal(e)
							}
							total += len(z)
						}
					}
					t.Logf("keys=%d rep=%d encode_mode=%d wall=%s bytes=%d", keys, rep, mode, time.Since(at), total)
				}
			}
			v, e := s.Verify(true)
			if e != nil || !v.OK() {
				t.Fatal(e, v.Issues)
			}
		})
	}
}
