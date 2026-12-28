package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"syscall"
	"testing"
	"time"
)

func manifestResidual2626(m manifestV1) ([]byte, bool) {
	if m.TotalLength <= 0 || len(m.Chunks) != 1 || m.Chunks[0].Length != m.TotalLength || m.Chunks[0].SHA256 != m.ObjectSHA256 || m.pages != nil || m.resume != nil {
		return nil, false
	}
	sha, e := decodeHexSHA256(m.ObjectSHA256)
	if e != nil {
		return nil, false
	}
	b := append([]byte{}, sha[:]...)
	b = binary.AppendUvarint(b, uint64(m.ManifestFormatVersion))
	b = binary.AppendUvarint(b, uint64(m.CDCFormatVersion))
	b = appendManifestString(b, m.HashAlgorithm)
	b = binary.AppendVarint(b, m.CreatedAt.Unix())
	b = binary.AppendUvarint(b, uint64(m.CreatedAt.Nanosecond()))
	flag := byte(0)
	if m.VerifiedIngest {
		flag |= 1
	}
	if m.Metadata == nil {
		flag |= 2
	}
	b = append(b, flag)
	b = binary.AppendUvarint(b, uint64(len(m.Metadata)))
	for _, kv := range m.Metadata {
		b = appendManifestString(b, kv.Key)
		b = appendManifestString(b, kv.Value)
	}
	return b, true
}
func reconstructManifest2626(p journalPutPayloadV2, res []byte) (manifestV1, error) {
	r := bytes.NewReader(res)
	var hash [32]byte
	if _, e := io.ReadFull(r, hash[:]); e != nil {
		return manifestV1{}, e
	}
	version, e := binary.ReadUvarint(r)
	if e != nil {
		return manifestV1{}, e
	}
	cdc, e := binary.ReadUvarint(r)
	if e != nil {
		return manifestV1{}, e
	}
	str := func() (string, error) {
		n, e := binary.ReadUvarint(r)
		if e != nil || n > uint64(r.Len()) {
			return "", fmt.Errorf("residual string")
		}
		v := make([]byte, int(n))
		_, e = io.ReadFull(r, v)
		return string(v), e
	}
	alg, e := str()
	if e != nil {
		return manifestV1{}, e
	}
	sec, e := binary.ReadVarint(r)
	if e != nil {
		return manifestV1{}, e
	}
	nano, e := binary.ReadUvarint(r)
	if e != nil || nano >= 1e9 {
		return manifestV1{}, fmt.Errorf("residual time")
	}
	flag, e := r.ReadByte()
	if e != nil || flag&^byte(3) != 0 {
		return manifestV1{}, fmt.Errorf("residual flags")
	}
	n, e := binary.ReadUvarint(r)
	if e != nil || n > 10000 {
		return manifestV1{}, fmt.Errorf("residual count")
	}
	var md []metadataKV
	if flag&2 == 0 {
		md = make([]metadataKV, 0, n)
	}
	for i := uint64(0); i < n; i++ {
		k, e := str()
		if e != nil {
			return manifestV1{}, e
		}
		v, e := str()
		if e != nil {
			return manifestV1{}, e
		}
		md = append(md, metadataKV{Key: k, Value: v})
	}
	if r.Len() != 0 {
		return manifestV1{}, fmt.Errorf("residual trailing bytes")
	}
	sum := hex.EncodeToString(hash[:])
	return manifestV1{ManifestFormatVersion: int(version), CDCFormatVersion: int(cdc), HashAlgorithm: alg, ManifestUUID: p.ManifestUUID, TotalLength: p.Size, Chunks: []chunkRef{{SHA256: sum, Length: p.Size}}, ObjectSHA256: sum, ETag: p.ETag, ContentType: p.ContentType, Metadata: md, CreatedAt: time.Unix(sec, int64(nano)).UTC(), VersionID: p.VersionID, VerifiedIngest: flag&1 != 0}, nil
}
func TestBacklogSingleManifestJournalResidual2626(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	dir := t.TempDir()
	s, e := OpenStore(dir)
	must(e)
	must(s.CreateBucket("fixture"))
	root := filepath.Join(runtime.GOROOT(), "src")
	count := 0
	type obj struct {
		key, path string
		digest    [32]byte
	}
	var files []obj
	var changes []TransactionChange
	flush := func() {
		if len(changes) > 0 {
			_, e := s.Transact(t.Context(), TransactionRequest{Version: 1, Do: changes})
			must(e)
			changes = nil
		}
	}
	e = filepath.WalkDir(root, func(path string, d fs.DirEntry, e error) error {
		if e != nil {
			return e
		}
		if count >= 4096 {
			return fs.SkipAll
		}
		if d.IsDir() || !d.Type().IsRegular() {
			return nil
		}
		fi, e := d.Info()
		if e != nil {
			return e
		}
		if fi.Size() < 1 || fi.Size() > 16<<10 {
			return nil
		}
		b, e := os.ReadFile(path)
		if e != nil {
			return e
		}
		key := fmt.Sprintf("item-%04d", count)
		q := TransactionChange{Put: "s3://fixture/" + key, Base64: b, ContentType: "application/octet-stream"}
		if count%7 == 0 {
			q.Metadata = map[string]string{"source": filepath.Base(path), "label": "native-user-metadata"}
		}
		if count%11 == 0 {
			q.ContentType = "text/plain"
		}
		files = append(files, obj{key, path, sha256.Sum256(b)})
		changes = append(changes, q)
		count++
		if len(changes) >= 128 {
			flush()
		}
		return nil
	})
	must(e)
	flush()
	if count != 4096 {
		t.Fatal("actual corpus", count)
	}
	snap, e := s.createSnapshot(snapshotDescriptorV1{SnapshotFormatVersion: snapshotFormatVersion, SnapshotID: newUUIDv7(), CreatedAt: time.Now().UTC(), SourceBucket: "fixture"}, s.publishSnapshotData)
	must(e)
	for i := 0; i < 128; i++ {
		b, e := os.ReadFile(files[i].path)
		must(e)
		_, e = s.PutObject("fixture", files[i].key, append(b, []byte("\nreplacement\n")...), "", nil)
		must(e)
	}
	s.sealSegments()
	must(s.Close())
	s, e = OpenStore(dir)
	must(e)
	defer s.Close()
	end, last := s.journalEnd()
	var txn transactionParts
	var total, eligible, exact int
	var rawBytes, residualBytes, recordCharge, blobModel, residualModel int64
	_, seq, _, ae, e := replayJournalRange(s.journal.log, 0, end, 0, false, txn.each(func(r journalRecord) error {
		if r.recType != recordTypePutObjectRootV2 && r.recType != recordTypePutObjectRoot {
			return nil
		}
		var p journalPutPayloadV2
		var sha [32]byte
		if journalIsBinPut(r.payload) {
			sha, e = decodeJournalBinPut(r.payload, &p)
		} else {
			e = json.Unmarshal(r.payload, &p)
			if e == nil {
				sha, e = decodeHexSHA256(p.ManifestSHA256)
			}
		}
		if e != nil {
			return e
		}
		total++
		man, data, e := s.readManifestSHA(p.ManifestUUID, sha)
		if e != nil {
			return e
		}
		if sha256.Sum256(data) != sha {
			return fmt.Errorf("source manifest proof")
		}
		residual, ok := manifestResidual2626(man)
		if !ok {
			return nil
		}
		eligible++
		rebuilt, e := reconstructManifest2626(p, residual)
		if e != nil {
			return e
		}
		wire, e := s.marshalManifest(rebuilt)
		if e != nil {
			return e
		}
		if !bytes.Equal(wire, data) {
			t.Logf("residual nonreconstructible id=%s orig=%d candidate=%d format=%q version=%q/%q", p.ManifestUUID, len(data), len(wire), data[:min(4, len(data))], p.VersionID, man.VersionID)
			return nil
		}
		exact++
		rawBytes += int64(len(data))
		residualBytes += int64(len(residual))
		blobModel += int64(len(data) + len(binary.AppendUvarint(nil, uint64(len(data)))))
		residualModel += int64(len(residual) + len(binary.AppendUvarint(nil, uint64(len(residual)))))
		if loc, ok := s.packLookup(sha); ok {
			recordCharge += int64(loc.stored) + s.newPackRecordBytes()
		} else {
			fi, e := os.Stat(filepath.Join(dir, "manifests", p.ManifestUUID+".json"))
			if e != nil {
				return e
			}
			if st, ok := fi.Sys().(*syscall.Stat_t); ok {
				recordCharge += st.Blocks * 512
			}
		}
		return nil
	}))
	must(e)
	must(ae)
	if seq != last || total != 4224 || eligible < 4000 {
		t.Fatal("actual journal coverage", seq, last, total, eligible)
	}
	for _, i := range []int{0, 127, 128, 4095} {
		f, e := s.SnapshotOpenFile(snap.SnapshotID, files[i].key)
		must(e)
		b, e := io.ReadAll(io.NewSectionReader(f, 0, f.Size))
		must(e)
		if sha256.Sum256(b) != files[i].digest {
			t.Fatal("retained snapshot")
		}
	}
	verdict, e := s.Verify(true)
	must(e)
	if !verdict.OK() {
		t.Fatal(verdict.Issues)
	}
	t.Logf("actual journal roots=%d eligible=%d exact reconstructed=%d journal bytes=%d current manifest raw=%d physical record charge=%d inline whole model=%d residual model=%d residual raw=%d", total, eligible, exact, end, rawBytes, recordCharge, blobModel, residualModel, residualBytes)
}
