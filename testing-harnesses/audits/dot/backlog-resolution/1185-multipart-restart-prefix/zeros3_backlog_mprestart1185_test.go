package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"sync/atomic"
	"syscall"
	"testing"
	"time"
)

func cpu1185() int64 {
	var r syscall.Rusage
	syscall.Getrusage(syscall.RUSAGE_SELF, &r)
	return (r.Utime.Sec+r.Stime.Sec)*1e9 + (r.Utime.Usec+r.Stime.Usec)*1e3
}
func TestBacklogMPRestart1185(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_1185_ROOT")
	elf, e := os.ReadFile(filepath.Join(root, "exe71/f6020da0439d4ae0cfb017bd66b943afba88cefd/zeros3"))
	if e != nil || fmt.Sprintf("%x", sha256.Sum256(elf)) != "e6cee5d7efb0844c3174cc7dcbaa978ab127849cb68101b01a07b5363cfb3117" {
		t.Fatal("exact ELF source", e)
	}
	var mix []byte
	for _, src := range [][2]string{
		{"wholetrace47/corpus/410606201f1b97f87b007ecedd0cd6629031b185.go.txt", "4d4a1dfb12f6459d594a1c5edfe3e7bb67669f2b744de7f4355a7f9ee61bd38e"},
		{"dex111-corpus/loop-20302.dex", "300b9bfca43691ddfef33bc0dc21f871b148f11195b3010320df73bf6bb22c03"},
		{"ckshard700-native/base-qkv.safetensors", "db11b2e63335e52fee44adc7058b459926296664c92a967f429db6c61aa8fed3"},
		{"ckshard700-native/instruct-qkv.safetensors", "19618577644f98fdfab8d6c2f14605f129a370927c3b1312e6f97933f1c61678"},
	} {
		b, e := os.ReadFile(filepath.Join(root, src[0]))
		if e != nil || fmt.Sprintf("%x", sha256.Sum256(b)) != src[1] {
			t.Fatal("source identity", src[0], e)
		}
		mix = append(mix, b...)
	}
	mix = append(mix, elf[:8<<20]...)
	const partSize = 5 << 20
	for _, cohort := range []struct {
		name string
		data []byte
	}{{"elf", elf[:4*partSize]}, {"mixed", mix[:4*partSize]}} {
		t.Run(cohort.name, func(t *testing.T) {
			var chunks []chunkRef
			want := fmt.Sprintf("%x", sha256.Sum256(cohort.data))
			for rot := 0; rot < 3; rot++ {
				for j := 0; j < 2; j++ {
					mode := (rot + j) % 2
					t.Run(fmt.Sprintf("rot=%d/reopen=%d", rot, mode), func(t *testing.T) {
						dir := t.TempDir()
						s, e := OpenStore(dir)
						if e != nil {
							t.Fatal(e)
						}
						defer func() { s.Close() }()
						avail, total, e := statfsSpace(dir)
						if e != nil || avail < 2*spaceFloorAuto(total)+(48<<20) {
							t.Fatal("actual fixture available", avail, total, e)
						}
						if s.writeMultipartAdopt || s.segFor(ingestOptions{size: int64(len(cohort.data))}) || ingestAblate.noPrefix || ingestAblate.noAssemble {
							t.Fatal("not ordinary prefix path")
						}
						if e = s.CreateBucket("b"); e != nil {
							t.Fatal(e)
						}
						id, e := s.CreateMultipartUpload("b", "object", "application/octet-stream", nil)
						if e != nil {
							t.Fatal(e)
						}
						requests := []completedPart{}
						for i := 0; i < 4; i++ {
							b := cohort.data[i*partSize : (i+1)*partSize]
							end := s.beginOp()
							tap := s.startMultipartHash("b", "object", id, i+1)
							ing, e := s.ingestStream(tap.wrap(bytes.NewReader(b)), true, ingestOptions{size: int64(len(b)), noObject: tap == nil, part: i + 1})
							if e != nil {
								end()
								t.Fatal(e)
							}
							tap.finish(&ing)
							etag, e := s.commitPart("b", "object", id, i+1, ing)
							end()
							if e != nil {
								t.Fatal(e)
							}
							requests = append(requests, completedPart{PartNumber: i + 1, ETag: etag})
							s.prefixWG.Wait()
						}
						s.extendPrefix("b", "object", id)
						s.prefixWG.Wait()
						s.mu.Lock()
						up := s.uploads[id]
						if up == nil || up.prefix == nil || len(up.prefix.parts) != 4 {
							s.mu.Unlock()
							t.Fatal("complete resident prefix not exercised")
						}
						st := up.prefix.states[3]
						stateBytes := len(st.sha)
						walkCount, walkCarry := 0, 0
						if st.walk != nil {
							walkCount = len(st.walk.places)
							walkCarry = len(st.walk.carry)
						}
						prefixRefs := 0
						for _, p := range up.prefix.parts {
							prefixRefs += len(p.chunks)
						}
						s.mu.Unlock()
						if mode == 1 {
							if e = s.Close(); e != nil {
								t.Fatal(e)
							}
							s, e = OpenStore(dir)
							if e != nil {
								t.Fatal(e)
							}
							s.mu.Lock()
							up := s.uploads[id]
							if up == nil || up.prefix != nil {
								s.mu.Unlock()
								t.Fatal("expected clean restart lost in-memory prefix")
							}
							s.mu.Unlock()
						}
						var reads atomic.Int64
						old := testHook
						testHook = func(point string) {
							if point == hookMultipartSourcePayload {
								reads.Add(1)
							}
							if old != nil {
								old(point)
							}
						}
						end := s.beginOp()
						cpu, start := cpu1185(), time.Now()
						_, man, e := s.CompleteMultipartUpload("b", "object", id, requests)
						elapsed, cp := time.Since(start), cpu1185()-cpu
						end()
						testHook = old
						if e != nil || man.ObjectSHA256 != want || man.TotalLength != int64(len(cohort.data)) {
							t.Fatal("native exact completion", e)
						}
						if chunks == nil {
							chunks = slices.Clone(man.Chunks)
						} else if !slices.Equal(chunks, man.Chunks) {
							t.Fatal("exact canonical chunk geometry")
						}
						_, sm, e := s.headServed("b", "object")
						if e != nil {
							t.Fatal(e)
						}
						rd := s.openServedReader(sm, byteRange{0, int64(len(cohort.data)) - 1})
						at := 0
						for {
							b, e := rd.next()
							if !bytes.Equal(b, cohort.data[at:at+len(b)]) {
								rd.close()
								t.Fatal("exact body")
							}
							at += len(b)
							if e == io.EOF {
								break
							}
							if e != nil {
								rd.close()
								t.Fatal(e)
							}
						}
						rd.close()
						if at != len(cohort.data) {
							t.Fatal("length")
						}
						vr, e := s.Verify(true)
						if e != nil || !vr.OK() {
							t.Fatal("deep", e, vr.Issues)
						}
						t.Logf("prefix1185 family=%s rot=%d reopen=%d bytes=%d refs=%d sha_state=%d walk_places=%d walk_carry=%d payload_reads=%d cpu_ns=%d wall_ns=%d file_avail=%d floor=%d sha=%s", cohort.name, rot, mode, len(cohort.data), prefixRefs, stateBytes, walkCount, walkCarry, reads.Load(), cp, elapsed.Nanoseconds(), avail, 2*spaceFloorAuto(total), want)
					})
				}
			}
		})
	}
}
