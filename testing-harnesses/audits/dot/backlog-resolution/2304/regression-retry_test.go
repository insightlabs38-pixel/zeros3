package main

import (
 "archive/tar"
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"io"
	"os"
	"runtime"
	"testing"
	"time"
)

func parseRecordMetadata2304(frame []byte, reuse, poison bool) ([]*authRecord, error) {
	r := bytes.NewReader(frame)
	head := make([]byte, len(authXferMagic))
	if _, e := io.ReadFull(r, head); e != nil || string(head) != authXferMagic {
		return nil, errAuthCorrupt
	}
	n, e := binary.ReadUvarint(r)
	if e != nil || n == 0 || n > 1<<16 {
		return nil, errAuthCorrupt
	}
	var records []*authRecord
	var scratch []byte
	for range n {
		l, e := binary.ReadUvarint(r)
		if e != nil || l > authMaxRecord {
			return nil, errAuthCorrupt
		}
		var b []byte
		if reuse && l <= 1<<20 {
			if cap(scratch) < int(l) {
				scratch = make([]byte, l)
			}
			b = scratch[:l]
		} else {
			b = make([]byte, l)
		}
		if _, e = io.ReadFull(r, b); e != nil {
			return nil, e
		}
		rec, e := unmarshalAuthRecord(b)
		if e != nil {
			return nil, e
		}
		records = append(records, rec)
		if poison {
			for i := range b {
				b[i] = byte(i*97 + 31)
			}
		}
	}
	return records, nil
}
func TestBacklogRecordScratch2304(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	raw, e := os.ReadFile("/tmp/zs-base227/zeros3.go")
	must(e)
	s, e := OpenStore(t.TempDir())
	must(e)
	defer s.Close()
	must(s.CreateBucket("records"))
	var records []*authRecord
	var bodies [][]byte
	// Actual source-backed native pins with real verified components and a
	// distinct SHA per body; store records through production proof/publication.
	for i := 0; i < 48; i++ {
		count := 1 + i%8
		if i == 10 {
			count = 512
		}
		if i == 20 {
			count = 1024
		}
		if i == 30 {
			count = 4096
		}
		b := s.newComponentSink()
		var pieces []authPiece
		var body bytes.Buffer
		for j := 0; j < count; j++ {
			at := (i*71321 + j*997) % (len(raw) - 512)
			p := bytes.Clone(raw[at : at+512])
			p = append(p, []byte(fmt.Sprintf(":%d:%d", i, j))...)
			sum := sha256.Sum256(p)
			must(b.add(sum, p))
			pieces = append(pieces, authPiece{SHA: sum, Len: int64(len(p))})
			body.Write(p)
		}
		must(b.Flush())
		b.Abort()
		p := body.Bytes()
		rec := &authRecord{SHA: sha256.Sum256(p), Size: int64(len(p)), Gen: 1, Form: authFormPin, Pieces: pieces}
		proof := s.newAuthProofSet()
		_, _, e = proof.prove(t.Context(), rec, nil, 2, nil)
		must(e)
		proof.close()
		must(s.authPublish(rec))
		records = append(records, rec)
		bodies = append(bodies, p)
	}
	// A real external gzip archive's native representation proves nested root and
	// descriptor ownership; no opaque fake record geometry.
	gz, e := os.ReadFile("/tmp/zs-resume/studies/2229/layer.tar.gz")
	must(e)
	en, e := s.PutObject("records", "real-gzip", gz, "application/gzip", nil)
	must(e)
	man, e := s.readVerifiedManifest(en.manifestUUID, en.manifestSHA256)
	must(e)
	root, _, e := s.repConstructAt(man, nil, nil, 0, true)
	must(e)
	rec := &authRecord{SHA: sha256.Sum256(gz), Size: int64(len(gz)), Gen: 1, Form: authFormRep, Root: root}
	ps := s.newAuthProofSet()
	_, _, e = ps.prove(t.Context(), rec, nil, 2, nil)
	must(e)
	ps.close()
	must(s.authPublish(rec))
	records = append(records, rec)
	bodies = append(bodies, gz)
    // Gzip is genuinely decoded and proven but need not own virtual
    // descriptors. Add a stdlib-produced TAR with a real source member
    // whose length requires native virtual component descriptors.
    gzipDescs:=len(root.Descs)
    var tarbuf bytes.Buffer
    tw:=tar.NewWriter(&tarbuf)
    source:=raw[:4<<20]
    must(tw.WriteHeader(&tar.Header{Name:"zeros3.go",Size:int64(len(source)),Mode:0644,Format:tar.FormatUSTAR}))
    _,e=tw.Write(source);must(e);must(tw.Close())
    archive:=tarbuf.Bytes()
    ten,e:=s.PutObject("records","source.tar",archive,"application/x-tar",nil);must(e)
    tm,e:=s.readVerifiedManifest(ten.manifestUUID,ten.manifestSHA256);must(e)
    tr,_,e:=s.repConstructAt(tm,nil,nil,0,true);must(e)
    trec:=&authRecord{SHA:sha256.Sum256(archive),Size:int64(len(archive)),Gen:1,Form:authFormRep,Root:tr}
    tp:=s.newAuthProofSet();_,_,e=tp.prove(t.Context(),trec,nil,2,nil);must(e);tp.close()
    must(s.authPublish(trec))
    records=append(records,trec);bodies=append(bodies,archive)
    if len(tr.Descs)==0{t.Fatal("actual source TAR nested descriptors absent")}
    t.Logf("actual gzip descriptors=%d, source TAR descriptors=%d",gzipDescs,len(tr.Descs))

	var frame bytes.Buffer
	must(s.writeAuthorityClosure(records, &frame, nil))
	canonical := make([][]byte, len(records))
	var meta int
	for i, r := range records {
		b, e := r.marshal()
		must(e)
		canonical[i] = b
		meta += len(b)
	}
	for _, reuse := range []bool{false, true} {
		got, e := parseRecordMetadata2304(frame.Bytes(), reuse, true)
		must(e)
		if len(got) != len(records) {
			t.Fatal("record count")
		}
		for i, r := range got {
			b, e := r.marshal()
			must(e)
			if !bytes.Equal(b, canonical[i]) {
				t.Fatal("retained parsed record after scratch poison", i)
			}
		}
	}
	for rep := 0; rep < 5; rep++ {
		for j := 0; j < 2; j++ {
			reuse := (rep+j)%2 == 1
			runtime.GC()
			var before, after runtime.MemStats
			runtime.ReadMemStats(&before)
			start := time.Now()
			for k := 0; k < 12; k++ {
				parsed, e := parseRecordMetadata2304(frame.Bytes(), reuse, false)
				must(e)
				if len(parsed) != len(records) || parsed[len(parsed)-1].SHA != records[len(records)-1].SHA {
					t.Fatal("actual parse")
				}
			}
			wall := time.Since(start)
			runtime.ReadMemStats(&after)
			t.Logf("reuse=%t rep=%d actual_records=%d metadata=%d frame=%d nested_desc=%d alloc=%d wall=%s", reuse, rep, len(records), meta, frame.Len(), len(root.Descs)+len(tr.Descs), after.TotalAlloc-before.TotalAlloc, wall)
		}
	}
	dest, e := OpenStore(t.TempDir())
	must(e)
	defer dest.Close()
	must(dest.ImportAuthorityClosure(bytes.NewReader(frame.Bytes())))
	ctx := dest.newAuthCtx()
	defer ctx.close()
	for i, r := range records {
		got, e := dest.authLoad(r.SHA)
		must(e)
		if got == nil {
			t.Fatal("actual imported record", i)
		}
		// Generation can normalize when a destination accepts a record; all native
		// decoded bodies and exact digest must still agree.
		body, _, e := ctx.body(r.SHA, 0, 1)
		must(e)
		buf := make([]byte, r.Size)
		n, e := body.ReadAt(buf, 0)
		if n != len(buf) || e != nil && e != io.EOF || !bytes.Equal(buf, bodies[i]) {
			t.Fatal("actual imported body", i, n, e)
		}
	}
	t.Logf("exact native offline import verified all %d recovered bodies", len(records))
}
