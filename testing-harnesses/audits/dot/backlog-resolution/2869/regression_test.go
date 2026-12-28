package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"io"
	"math"
	"os"
	"runtime"
	"slices"
	"strings"
	"syscall"
	"testing"
	"time"
)

func parseBundleManifestStock2859(uuid string, data []byte, want [32]byte) (manifestV1, error) {
	var m manifestV1
	data, nodes, err := openListImage(data) // a paged manifest comes with its nodes (section 5a)
	if err != nil {
		return m, bundleErr("manifest %s is malformed: %v", uuid, err)
	}
	if sha256.Sum256(data) != want {
		return m, bundleErr("manifest %s does not match its recorded sha256", uuid)
	}
	if nodes != nil {
		m, _, err = expandManifest(data, true, true, nil, listNodesFrom(nodes), nil)
	} else {
		err = unmarshalManifest(data, &m)
	}
	if err != nil {
		return m, bundleErr("manifest %s is malformed: %v", uuid, err)
	}
	if m.ManifestFormatVersion != manifestFormatVersion || m.CDCFormatVersion != cdcFormatVersion || m.HashAlgorithm != "sha256" {
		return m, bundleErr("manifest %s declares an unsupported format/CDC/hash version", uuid)
	}
	if m.ManifestUUID != uuid {
		return m, bundleErr("manifest record %s contains manifest %s", uuid, m.ManifestUUID)
	}
	var sum int64
	for _, c := range m.Chunks {
		if _, err := decodeHexSHA256(c.SHA256); err != nil {
			return m, bundleErr("manifest %s: chunk reference %q is malformed", uuid, c.SHA256)
		}
		if c.Length < 1 || c.Length > cdcMaxChunkSize {
			return m, bundleErr("manifest %s: chunk length %d is outside CDC bounds", uuid, c.Length)
		}
		sum += c.Length
	}
	if sum != m.TotalLength {
		return m, bundleErr("manifest %s: chunk lengths sum to %d, want total_length %d", uuid, sum, m.TotalLength)
	}
	return m, nil
}
func readBundleManifestsStock2859(hr io.Reader, refs []bundleManifestRef, emit func(uuid string, data []byte) error) ([]bundleChunkDesc, error) {
	var plan []bundleChunkDesc
	rec := make([]byte, bundleManifestHdr)
	for i, ref := range refs {
		if err := bundleReadFull(hr, rec, "manifest record"); err != nil {
			return nil, err
		}
		uuid := string(rec[:36])
		if !validSnapshotUUID(uuid) {
			return nil, bundleErr("manifest record %d has a malformed UUID", i)
		}
		if uuid != ref.uuid {
			if i > 0 && uuid == refs[i-1].uuid {
				return nil, bundleErr("duplicate manifest record %s", uuid)
			}
			if _, ok := slices.BinarySearchFunc(refs, uuid, func(r bundleManifestRef, id string) int { return strings.Compare(r.uuid, id) }); !ok {
				return nil, bundleErr("manifest %s is not referenced by the snapshot", uuid)
			}
			return nil, bundleErr("manifest %s is out of order or %s is missing", uuid, ref.uuid)
		}
		if [32]byte(rec[36:68]) != ref.sha {
			return nil, bundleErr("manifest %s declares a hash that conflicts with the snapshot", uuid)
		}
		n := binary.BigEndian.Uint32(rec[68:])
		if n == 0 || n > maxBundleManifest {
			return nil, bundleErr("manifest %s length %d is out of bounds", uuid, n)
		}
		data, err := bundleReadN(hr, int(n), "manifest "+uuid)
		if err != nil {
			return nil, err
		}
		m, err := parseBundleManifestStock2859(uuid, data, ref.sha)
		if err != nil {
			return nil, err
		}
		if plan, err = appendManifestChunks(plan, m); err != nil {
			return nil, err
		}
		if emit != nil {
			if err := emit(uuid, data); err != nil {
				return nil, err
			}
		}
	}
	return plan, nil
}

func readBundleManifestsPaged2869(hr io.Reader, refs []bundleManifestRef, emit func(uuid string, data []byte) error) ([]bundleChunkDesc, error) {
	var plan []bundleChunkDesc
	rec := make([]byte, bundleManifestHdr)
	for i, ref := range refs {
		if err := bundleReadFull(hr, rec, "manifest record"); err != nil {
			return nil, err
		}
		uuid := string(rec[:36])
		if !validSnapshotUUID(uuid) {
			return nil, bundleErr("manifest record %d has a malformed UUID", i)
		}
		if uuid != ref.uuid {
			if i > 0 && uuid == refs[i-1].uuid {
				return nil, bundleErr("duplicate manifest record %s", uuid)
			}
			if _, ok := slices.BinarySearchFunc(refs, uuid, func(r bundleManifestRef, id string) int { return strings.Compare(r.uuid, id) }); !ok {
				return nil, bundleErr("manifest %s is not referenced by the snapshot", uuid)
			}
			return nil, bundleErr("manifest %s is out of order or %s is missing", uuid, ref.uuid)
		}
		if [32]byte(rec[36:68]) != ref.sha {
			return nil, bundleErr("manifest %s declares a hash that conflicts with the snapshot", uuid)
		}
		n := binary.BigEndian.Uint32(rec[68:])
		if n == 0 || n > maxBundleManifest {
			return nil, bundleErr("manifest %s length %d is out of bounds", uuid, n)
		}
		data, err := bundleReadN(hr, int(n), "manifest "+uuid)
		if err != nil {
			return nil, err
		}
		plan, err = projectedPagedManifest2869(uuid, data, ref.sha, plan)
		if err != nil {
			return nil, err
		}
		if emit != nil {
			if err := emit(uuid, data); err != nil {
				return nil, err
			}
		}
	}
	return plan, nil
}

func projectedPagedManifest2869(id string, data []byte, want [32]byte, dst []bundleChunkDesc) ([]bundleChunkDesc, error) {
	fallback := func() ([]bundleChunkDesc, error) {
		m, e := parseBundleManifestStock2859(id, data, want)
		if e != nil {
			return nil, e
		}
		return appendManifestChunks(dst, m)
	}
	root, nodes, e := openListImage(data)
	if e != nil || nodes == nil || sha256.Sum256(root) != want {
		return fallback()
	}
	m, rows, e := expandManifest(root, false, true, nil, listNodesFrom(nodes), nil)
	if e != nil {
		return fallback()
	}
	if m.ManifestFormatVersion != manifestFormatVersion || m.CDCFormatVersion != cdcFormatVersion || m.HashAlgorithm != "sha256" || m.ManifestUUID != id {
		return fallback()
	}
	n := len(rows) / manifestBinChunk
	if len(rows)%manifestBinChunk != 0 || n > maxBundleChunkOccurrences-len(dst) {
		return fallback()
	}
	var total int64
	for i := 0; i < n; i++ {
		row := rows[i*manifestBinChunk:]
		l := int64(binary.LittleEndian.Uint32(row[32:]))
		if l < 1 || l > cdcMaxChunkSize || l > math.MaxInt64-total {
			return fallback()
		}
		total += l
	}
	if total != m.TotalLength {
		return fallback()
	}
	dst = slices.Grow(dst, n)
	for i := 0; i < n; i++ {
		row := rows[i*manifestBinChunk:]
		dst = append(dst, bundleChunkDesc{sha: [32]byte(row[:32]), length: binary.LittleEndian.Uint32(row[32:])})
	}
	return dst, nil
}
func TestBacklogNativePagedManifestProjection2869(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	raw, e := os.ReadFile("/tmp/zs-base235/zeros3.go")
	must(e)
	t.Setenv("ZEROS3_MANIFEST_PAGES", "on")
	s, e := OpenStore(t.TempDir())
	must(e)
	defer s.Close()
	must(s.CreateBucket("fixture"))
	s.writeBinaryManifests = true
	s.writeCompactManifests = true
	s.writeManifestPages = true
	wide := bytes.Repeat(raw, 8)
	n, e := s.PutObject("fixture", "base", wide, "application/octet-stream", nil)
	must(e)
	stored, e := s.loadManifestBytesH(n.manifestUUID, n.manifestSHA256, nil)
	must(e)
	if !isPagedManifest(stored) {
		t.Fatal("actual native paged manifest not produced", len(stored))
	}
	d, m, e := s.readBundleManifest(bundleManifestRef{n.manifestUUID, n.manifestSHA256})
	must(e)
	root, nodes, e := openListImage(d)
	must(e)
	if !isPagedManifest(root) || len(nodes) == 0 || len(m.Chunks) < pagedMinRows {
		t.Fatal("actual native portable list image")
	}
	t.Logf("actual native paged bytes=%d image=%d nodes=%d rows=%d body=%d", len(stored), len(d), len(nodes), len(m.Chunks), len(wide))
	for i := 0; i < 128; i++ {
		_, _, e = s.CopyObject(CopyObjectRequest{SrcBucket: "fixture", SrcKey: "base", DstBucket: "fixture", DstKey: fmt.Sprintf("alias/%04d", i), Directive: metadataDirectiveCopy})
		must(e)
	}
	id := newUUIDv7()
	_, e = s.createSnapshot(snapshotDescriptorV1{SnapshotFormatVersion: snapshotFormatVersion, SnapshotID: id, CreatedAt: time.Now().UTC(), SourceBucket: "fixture"}, s.publishSnapshotData)
	must(e)
	sp, e := s.planBundleSnapshot(id)
	must(e)
	var stream bytes.Buffer
	must(s.writeBundleManifestRecords(&stream, sp.refs))
	var callbackA, callbackB bytes.Buffer
	want, e := readBundleManifestsStock2859(bytes.NewReader(stream.Bytes()), sp.refs, func(_ string, b []byte) error { _, e := callbackA.Write(b); return e })
	must(e)
	got, e := readBundleManifestsPaged2869(bytes.NewReader(stream.Bytes()), sp.refs, func(_ string, b []byte) error { _, e := callbackB.Write(b); return e })
	must(e)
	if !slices.Equal(want, got) || !bytes.Equal(callbackA.Bytes(), callbackB.Bytes()) {
		t.Fatal("exact native paged stream")
	}
	hold := s.maintRun.hold()
	defer hold()
	for rep := 0; rep < 6; rep++ {
		for j := 0; j < 2; j++ {
			mode := (rep + j) % 2
			runtime.GC()
			var m0, m1 runtime.MemStats
			var u0, u1 syscall.Rusage
			must(syscall.Getrusage(syscall.RUSAGE_SELF, &u0))
			runtime.ReadMemStats(&m0)
			at := time.Now()
			for k := 0; k < 4; k++ {
				var p []bundleChunkDesc
				if mode == 0 {
					p, e = readBundleManifestsStock2859(bytes.NewReader(stream.Bytes()), sp.refs, nil)
				} else {
					p, e = readBundleManifestsPaged2869(bytes.NewReader(stream.Bytes()), sp.refs, nil)
				}
				must(e)
				if !slices.Equal(p, want) {
					t.Fatal("exact native paged repeat")
				}
			}
			wall := time.Since(at)
			runtime.ReadMemStats(&m1)
			must(syscall.Getrusage(syscall.RUSAGE_SELF, &u1))
			cpu := func(u syscall.Rusage) int64 {
				return (u.Utime.Sec+u.Stime.Sec)*1000000000 + (u.Utime.Usec+u.Stime.Usec)*1000
			}
			t.Logf("native paged projection mode=%d rep=%d refs=%d occurrences=%d elapsed=%s cpu_ns=%d alloc=%d", mode, rep, len(sp.refs), len(want), wall, cpu(u1)-cpu(u0), m1.TotalAlloc-m0.TotalAlloc)
		}
	}
	f, e := os.CreateTemp(t.TempDir(), "paged-*.zsb")
	must(e)
	_, e = s.exportBundle(id, f, false)
	must(e)
	_, e = f.Seek(0, io.SeekStart)
	must(e)
	v, e := readBundle(f, bundleSink{})
	must(e)
	must(f.Close())
	if v.ChunkOccurrences != int64(len(want)) {
		t.Fatal("actual portable list image reader")
	}
	proof, e := s.Verify(true)
	must(e)
	if !proof.OK() {
		t.Fatal(proof.Issues)
	}
}
