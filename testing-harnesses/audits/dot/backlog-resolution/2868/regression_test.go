package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"reflect"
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

func readBundleManifestsProjection2868(hr io.Reader, refs []bundleManifestRef, emit func(uuid string, data []byte) error) ([]bundleChunkDesc, error) {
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
		_, plan, err = projectedManifest2868(uuid, data, ref.sha, plan)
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

func TestBacklogNativeProjectedManifest2868(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	raw, e := os.ReadFile("/tmp/zs-base235/zeros3.go")
	must(e)
	for _, mode := range []string{"json", "binary", "compact"} {
		t.Run(mode, func(t *testing.T) {
			s, e := OpenStore(t.TempDir())
			must(e)
			defer s.Close()
			hold := s.maintRun.hold()
			defer hold()
			must(s.CreateBucket("fixture"))
			s.writeBinaryManifests = mode != "json"
			s.writeCompactManifests = mode == "compact"
			for i, body := range [][]byte{raw[:4096], raw[:256<<10], raw, append(bytes.Clone(raw), raw...)} {
				_, e := s.PutObject("fixture", fmt.Sprintf("source/%d", i), body, "application/octet-stream", nil)
				must(e)
				for j := 0; j < 128; j++ {
					_, _, e = s.CopyObject(CopyObjectRequest{SrcBucket: "fixture", SrcKey: fmt.Sprintf("source/%d", i), DstBucket: "fixture", DstKey: fmt.Sprintf("alias/%d/%d", i, j), Directive: metadataDirectiveCopy})
					must(e)
				}
			}
			id := newUUIDv7()
			_, e = s.createSnapshot(snapshotDescriptorV1{SnapshotFormatVersion: snapshotFormatVersion, SnapshotID: id, CreatedAt: time.Now().UTC(), SourceBucket: "fixture"}, s.publishSnapshotData)
			must(e)
			sp, e := s.planBundleSnapshot(id)
			must(e)
			var stream bytes.Buffer
			must(s.writeBundleManifestRecords(&stream, sp.refs))
			var decoded []byte
			stock, e := readBundleManifestsStock2859(bytes.NewReader(stream.Bytes()), sp.refs, func(uuid string, b []byte) error { decoded = append(decoded, b...); return nil })
			must(e)
			var next []byte
			got, e := readBundleManifestsProjection2868(bytes.NewReader(stream.Bytes()), sp.refs, func(uuid string, b []byte) error { next = append(next, b...); return nil })
			must(e)
			if !slices.Equal(stock, got) || !bytes.Equal(decoded, next) {
				t.Fatal("exact native manifest plan or callback differs")
			}
			// Compare exact matched ordinary errors using original parser, complete
			// native manifest semantics including necessary fields and exact digest.
			ref := sp.refs[0]
			data, m, e := s.readBundleManifest(ref)
			must(e)
			cases := [][]byte{data, []byte("{}"), []byte("{")}
			bad := m
			bad.ManifestUUID = "different"
			b, e := json.Marshal(bad)
			must(e)
			cases = append(cases, b)
			bad = m
			bad.TotalLength++
			b, e = json.Marshal(bad)
			must(e)
			cases = append(cases, b)
			if len(m.Chunks) > 0 {
				bad = m
				bad.Chunks = slices.Clone(m.Chunks)
				bad.Chunks[0].SHA256 = "oops"
				b, e = json.Marshal(bad)
				must(e)
				cases = append(cases, b)
			}
			for i, body := range cases {
				sum := sha256.Sum256(body)
				if i == 0 {
					sum = ref.sha
				} // paged image references the exact native descriptor SHA
				want, we := parseBundleManifestStock2859(ref.uuid, body, sum)
				var p []bundleChunkDesc
				actual, p, ae := projectedManifest2868(ref.uuid, body, sum, p)
				if we == nil && ae == nil {
					actual.Chunks = want.Chunks
				}
				if (we == nil) != (ae == nil) || we != nil && we.Error() != ae.Error() || (we == nil && !reflect.DeepEqual(want, actual)) {
					t.Fatal("native exact validation difference", i, we, ae)
				}
				if we == nil {
					d, e := appendManifestChunks(nil, want)
					must(e)
					if !slices.Equal(d, p) {
						t.Fatal("exact plan")
					}
				} else if len(p) != 0 {
					t.Fatal("failed parse published plan length")
				}
			}
			for rep := 0; rep < 6; rep++ {
				for j := 0; j < 2; j++ {
					fused := (rep+j)%2 == 1
					runtime.GC()
					var u0, u1 syscall.Rusage
					must(syscall.Getrusage(syscall.RUSAGE_SELF, &u0))
					var m0, m1 runtime.MemStats
					runtime.ReadMemStats(&m0)
					at := time.Now()
					for k := 0; k < 4; k++ {
						var p []bundleChunkDesc
						if fused {
							p, e = readBundleManifestsProjection2868(bytes.NewReader(stream.Bytes()), sp.refs, nil)
						} else {
							p, e = readBundleManifestsStock2859(bytes.NewReader(stream.Bytes()), sp.refs, nil)
						}
						must(e)
						if !slices.Equal(p, stock) {
							t.Fatal("exact repetition")
						}
					}
					elapsed := time.Since(at)
					runtime.ReadMemStats(&m1)
					must(syscall.Getrusage(syscall.RUSAGE_SELF, &u1))
					cpu := func(u syscall.Rusage) int64 {
						return (u.Utime.Sec+u.Stime.Sec)*1000000000 + (u.Utime.Usec+u.Stime.Usec)*1000
					}
					t.Logf("actual manifest stream mode=%s fused=%v rep=%d refs=%d occurrences=%d wall=%s allocation=%d cpu_ns=%d", mode, fused, rep, len(sp.refs), len(stock), elapsed, m1.TotalAlloc-m0.TotalAlloc, cpu(u1)-cpu(u0))
				}
			}
			file, e := os.CreateTemp(t.TempDir(), "verified-bundle-*.zsb")
			must(e)
			_, e = s.exportBundle(id, file, true)
			must(e)
			_, e = file.Seek(0, io.SeekStart)
			must(e)
			v, e := readBundle(file, bundleSink{})
			must(e)
			must(file.Close())
			if v.ChunkOccurrences != int64(len(stock)) {
				t.Fatal("native full portable roundtrip", v)
			}
			proof, e := s.Verify(true)
			must(e)
			if !proof.OK() {
				t.Fatal(proof.Issues)
			}
		})
	}
}

// Planner-only exact projection; never used by serving or diagnostics.
// Current shared binary decoder already validates raw rows; current shared
// canonical JSON scanner validates array syntax. The non-array JSON object
// must additionally roundtrip canonically, and any uncertainty falls back.
func projectedManifest2868(id string, data []byte, want [32]byte, dst []bundleChunkDesc) (manifestV1, []bundleChunkDesc, error) {
	fallback := func() (manifestV1, []bundleChunkDesc, error) {
		m, e := parseBundleManifestStock2859(id, data, want)
		if e != nil {
			return m, nil, e
		}
		p, e := appendManifestChunks(dst, m)
		return m, p, e
	}
	bin := isBinaryManifest(data) && !isPagedManifest(data)
	if bin && len(data) < 512 || !bin && (len(data) < 8192 || len(data) < 2 || data[0] != '{' || data[1] != '"') {
		return fallback()
	}
	if sha256.Sum256(data) != want {
		return fallback()
	}
	identity := func(m manifestV1) error {
		if m.ManifestFormatVersion != manifestFormatVersion || m.CDCFormatVersion != cdcFormatVersion || m.HashAlgorithm != "sha256" {
			return bundleErr("manifest %s declares an unsupported format/CDC/hash version", id)
		}
		if m.ManifestUUID != id {
			return bundleErr("manifest record %s contains manifest %s", id, m.ManifestUUID)
		}
		return nil
	}
	if bin {
		m, rows, e := decodeBinaryManifestRows(data, false)
		if e != nil {
			return fallback()
		}
		if e = identity(m); e != nil {
			return m, nil, e
		}
		n := len(rows) / manifestBinChunk
		if n > maxBundleChunkOccurrences-len(dst) {
			return m, nil, bundleErr("snapshot references more than %d chunk occurrences", maxBundleChunkOccurrences)
		}
		dst = slices.Grow(dst, n)
		for i := 0; i < n; i++ {
			r := rows[i*manifestBinChunk:]
			dst = append(dst, bundleChunkDesc{sha: [32]byte(r[:32]), length: binary.LittleEndian.Uint32(r[32:])})
		}
		return m, dst, nil
	}
	pre, post, sums, ends, ok := scanCanonicalChunks(data)
	if !ok {
		return fallback()
	}
	spliced := make([]byte, 0, len(pre)+2+len(post))
	spliced = append(spliced, pre...)
	spliced = append(spliced, '[', ']')
	spliced = append(spliced, post...)
	var m manifestV1
	if e := json.Unmarshal(spliced, &m); e != nil {
		return fallback()
	}
	canonical, e := json.Marshal(m)
	if e != nil || !bytes.Equal(canonical, spliced) {
		return fallback()
	}
	if e = identity(m); e != nil {
		return m, nil, e
	}
	var prior int64
	for _, end := range ends {
		n := end - prior
		if n < 1 || n > cdcMaxChunkSize {
			return fallback()
		}
		prior = end
	}
	if prior != m.TotalLength {
		return fallback()
	}
	if len(ends) > maxBundleChunkOccurrences-len(dst) {
		return m, nil, bundleErr("snapshot references more than %d chunk occurrences", maxBundleChunkOccurrences)
	}
	dst = slices.Grow(dst, len(ends))
	prior = 0
	for i, end := range ends {
		dst = append(dst, bundleChunkDesc{sha: [32]byte(sums[32*i : 32*i+32]), length: uint32(end - prior)})
		prior = end
	}
	return m, dst, nil
}
