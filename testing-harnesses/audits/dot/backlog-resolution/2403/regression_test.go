package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"
)

func TestBacklogSealedJournalParity2403(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	t.Setenv("ZEROS3_JOURNAL_FORMAT", "v1")
	t.Setenv("ZEROS3_JOURNAL_FOLD", "off")
	raw, e := os.ReadFile("/tmp/zs-base235/zeros3.go")
	must(e)
	if fmt.Sprintf("%x", sha256.Sum256(raw)) != "f590bad07f2f365197b3f6417bfb6ac20ada41cc40add27de6f8da1842484f69" {
		t.Fatal("owner")
	}
	root := t.TempDir()
	s, e := OpenStore(root)
	must(e)
	defer func() { s.Close() }()
	must(s.CreateBucket("journal-data"))
	key := func(i int) string {
		q := fmt.Sprintf("source/%06d/", i)
		for j := range 8 {
			at := (i*7919 + j*71237) % (len(raw) - 161)
			q += fmt.Sprintf("%x", sha256.Sum256(raw[at:at+161]))
		}
		return q
	}
	body := func(i int) string { at := (i * 239) % (len(raw) - 192); return string(raw[at : at+192]) }
	for stage := range 2 {
		for group := range 64 {
			req := TransactionRequest{Version: 1}
			for j := range 64 {
				i := stage*4096 + group*64 + j
				b := body(i)
				req.Do = append(req.Do, TransactionChange{Put: "s3://journal-data/" + key(i), Text: &b})
			}
			res, e := s.Transact(t.Context(), req)
			must(e)
			if res.Written != 64 {
				t.Fatal("actual journal transaction", res)
			}
		}
		end, seq := s.journalEnd()
		rep, e := s.sealJournal(sealOptions{limit: end, limitSeq: int64(seq), min: 1})
		must(e)
		if rep.NewSegments == 0 || rep.SealedEnd != end {
			t.Fatal("native seal", rep)
		}
		t.Logf("seal stage=%d logical=%d native_stored=%d segments=%d frontier=%d", stage, rep.NewLogical, rep.NewStored, rep.NewSegments, seq)
	}
	end, seq := s.journalEnd()
	full := make([]byte, end)
	n, e := s.journal.log.ReadAt(full, 0)
	must(e)
	if int64(n) != end {
		t.Fatal("logical input")
	}
	original := sha256.Sum256(full)
	desc := s.journal.log.st.Load().desc
	if desc.End != end || desc.LastSeq != seq || len(desc.Segs) < 2 {
		t.Fatal("descriptor frontier")
	}
	for _, m := range []int{1, 2} {
		uniqueCopy := map[[32]byte]int{}
		uniqueParity := map[[32]byte]int{}
		var fullRows, tailBytes, proof, sourceBytes, fullAlloc int64
		start := time.Now()
		for _, seg := range desc.Segs {
			p := filepath.Join(root, "journal", journalHistoryDir, seg.name())
			b, e := os.ReadFile(p)
			must(e)
			if int64(len(b)) != seg.Size || seg.Run {
				t.Fatal("native physical segment")
			}
			// Exact file SHA is checked independently from the native descriptor; native Verify and logical reopen also check the seal.
			fid := sha256.Sum256(b)
			if fid != seg.SHA {
				t.Fatal("exact native descriptor file side identity")
			}
			sourceBytes += int64(len(b))
			fullAlloc += allocatedBytes(p)
			for at := 0; at < len(b); at += int(protMetaPiece) {
				part := b[at:min(at+int(protMetaPiece), len(b))]
				uniqueCopy[sha256.Sum256(part)] = len(part)
			}
			rowSize := int(protRowK * protMetaPiece)
			count := len(b) / rowSize
			fullRows += int64(count)
			copyTail := b[count*rowSize:]
			tailBytes += int64(len(copyTail))
			for at := 0; at < len(copyTail); at += int(protMetaPiece) {
				part := copyTail[at:min(at+int(protMetaPiece), len(copyTail))]
				uniqueParity[sha256.Sum256(part)] = len(part)
				proof += 32
			}
			assembled := bytes.Clone(b)
			for r := range count {
				start := r * rowSize
				cols := make([][]byte, protRowK+m)
				sums := make([][32]byte, protRowK)
				for j := range protRowK {
					at := start + j*int(protMetaPiece)
					cols[j] = b[at : at+int(protMetaPiece)]
					sums[j] = sha256.Sum256(cols[j])
					proof += 32
				}
				for i := range m {
					c := make([]byte, protMetaPiece)
					for j := range protRowK {
						protMulAdd(c, cols[j], protCoef(protRowK, protRowK+i, j))
					}
					cols[protRowK+i] = c
					uniqueParity[sha256.Sum256(c)] = len(c)
					proof += 32
				}
				// Encode and independently reconstruct every systematic omission; with M=2 include two omissions in each row.
				for j := range protRowK {
					use := make([]int, 0, protRowK)
					missing := []int{j}
					if m == 2 {
						missing = append(missing, (j+7)%protRowK)
						slices.Sort(missing)
					}
					for c := range cols {
						if !slices.Contains(missing, c) && len(use) < protRowK {
							use = append(use, c)
						}
					}
					inv, e := protDecoder(protRowK, use)
					must(e)
					for _, lost := range missing {
						out := make([]byte, protMetaPiece)
						for i, c := range use {
							protMulAdd(out, cols[c], inv[lost][i])
						}
						if sha256.Sum256(out) != sums[lost] || !bytes.Equal(out, cols[lost]) {
							t.Fatal("exact native code")
						}
						copy(assembled[start+lost*int(protMetaPiece):], out)
					}
				}
				if len(cols)-m-1 >= protRowK {
					t.Fatal("invalid insufficient-members reference")
				}
			}
			if sha256.Sum256(assembled) != fid || !bytes.Equal(assembled, b) {
				t.Fatal("complete physical byte identity")
			}
			t.Logf("m=%d actual_segment=%s bytes=%d full_rows=%d tail=%d sha=%x", m, seg.name(), len(b), count, len(copyTail), fid)
		}
		if fullRows < 1 {
			t.Fatal("actual sealed data must span full parity row")
		}
		var copyBytes, parityBytes, copyAlloc, parityAlloc int64
		for _, x := range uniqueCopy {
			copyBytes += int64(x)
			copyAlloc += int64((x + 4095) &^ 4095)
		}
		for _, x := range uniqueParity {
			parityBytes += int64(x)
			parityAlloc += int64((x + 4095) &^ 4095)
		}
		t.Logf("m=%d actual_segments=%d physical_source=%d source_alloc=%d full_rows=%d copied_tail=%d unique_piece_copy=%d modeled_copy_alloc=%d parity_and_tail_unique=%d modeled_parity_alloc=%d digest_list_bytes=%d local_row_recovery_only=true proof_wall=%s", m, len(desc.Segs), sourceBytes, fullAlloc, fullRows, tailBytes, copyBytes, copyAlloc, parityBytes, parityAlloc, proof, time.Since(start))
	}
	v, e := s.Verify(true)
	must(e)
	if !v.OK() {
		t.Fatal(v.Issues)
	}
	must(s.Close())
	s, e = OpenStore(root)
	must(e)
	last, lastseq := s.journalEnd()
	if last != end || lastseq != seq {
		t.Fatal("reopen frontier")
	}
	b := make([]byte, last)
	n, e = s.journal.log.ReadAt(b, 0)
	must(e)
	if int64(n) != last || sha256.Sum256(b) != original || !bytes.Equal(b, full) {
		t.Fatal("exact native logical bytes")
	}
	for _, i := range []int{0, 63, 4095, 4096, 8191} {
		_, p, e := s.GetObject("journal-data", key(i))
		must(e)
		if string(p) != body(i) {
			t.Fatal("native body", i)
		}
	}
}
