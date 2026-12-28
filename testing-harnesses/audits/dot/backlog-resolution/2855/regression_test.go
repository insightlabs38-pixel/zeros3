package main

import (
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"fmt"
	"os"
	"reflect"
	"runtime"
	"slices"
	"testing"
	"time"
)

func parsePlan2855(uuid string, data []byte, want [32]byte, dst []bundleChunkDesc) (manifestV1, []bundleChunkDesc, error) {
	var m manifestV1
	data, nodes, err := openListImage(data) // a paged manifest comes with its nodes (section 5a)
	if err != nil {
		return m, nil, bundleErr("manifest %s is malformed: %v", uuid, err)
	}
	if sha256.Sum256(data) != want {
		return m, nil, bundleErr("manifest %s does not match its recorded sha256", uuid)
	}
	if nodes != nil {
		m, _, err = expandManifest(data, true, true, nil, listNodesFrom(nodes), nil)
	} else {
		err = unmarshalManifest(data, &m)
	}
	if err != nil {
		return m, nil, bundleErr("manifest %s is malformed: %v", uuid, err)
	}
	if m.ManifestFormatVersion != manifestFormatVersion || m.CDCFormatVersion != cdcFormatVersion || m.HashAlgorithm != "sha256" {
		return m, nil, bundleErr("manifest %s declares an unsupported format/CDC/hash version", uuid)
	}
	if m.ManifestUUID != uuid {
		return m, nil, bundleErr("manifest record %s contains manifest %s", uuid, m.ManifestUUID)
	}
	var sum int64
	base := len(dst)
	// Keep the same decode and validation order. No successful caller result
	// is returned until total and occurrence bounds have been checked.
	dst = slices.Grow(dst, len(m.Chunks))
	for _, c := range m.Chunks {
		digest, err := decodeHexSHA256(c.SHA256)
		if err != nil {
			return m, nil, bundleErr("manifest %s: chunk reference %q is malformed", uuid, c.SHA256)
		}
		if c.Length < 1 || c.Length > cdcMaxChunkSize {
			return m, nil, bundleErr("manifest %s: chunk length %d is outside CDC bounds", uuid, c.Length)
		}
		sum += c.Length
		dst = append(dst, bundleChunkDesc{sha: digest, length: uint32(c.Length)})
	}
	if sum != m.TotalLength {
		return m, nil, bundleErr("manifest %s: chunk lengths sum to %d, want total_length %d", uuid, sum, m.TotalLength)
	}
	if len(dst) > maxBundleChunkOccurrences || len(dst)-base != len(m.Chunks) {
		return m, nil, bundleErr("snapshot references more than %d chunk occurrences", maxBundleChunkOccurrences)
	}
	return m, dst, nil
}
func TestBacklogNativeManifestPlan2855(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	raw, e := os.ReadFile("/tmp/zs-base235/zeros3.go")
	must(e)
	var z bytes.Buffer
	gz := gzip.NewWriter(&z)
	_, e = gz.Write(raw)
	must(e)
	must(gz.Close())
	type item struct {
		uuid string
		sha  [32]byte
		data []byte
		want manifestV1
		plan []bundleChunkDesc
	}
	for _, mode := range []string{"json", "binary", "compact"} {
		t.Run(mode, func(t *testing.T) {
			s, e := OpenStore(t.TempDir())
			must(e)
			defer s.Close()
			must(s.CreateBucket("fixture"))
			if mode == "json" {
				s.writeBinaryManifests = false
				s.writeCompactManifests = false
			} else {
				s.writeBinaryManifests = true
				s.writeCompactManifests = mode == "compact"
			}
			var cases []item
			for i, body := range [][]byte{raw[:4<<10], raw[:256<<10], z.Bytes(), raw, append(bytes.Clone(raw), raw...)} {
				n, e := s.PutObject("fixture", fmt.Sprintf("%02d", i), body, "application/octet-stream", map[string]string{"source": "real compiled Go owner", "variant": fmt.Sprint(i)})
				must(e)
				ref := bundleManifestRef{n.manifestUUID, n.manifestSHA256}
				data, m, e := s.readBundleManifest(ref)
				must(e)
				plan, e := appendManifestChunks(nil, m)
				must(e)
				cases = append(cases, item{ref.uuid, ref.sha, data, m, plan})
				t.Logf("actual %s fixture=%d manifest=%d chunk refs=%d body=%d", mode, i, len(data), len(plan), len(body))
				// Exact bad SHA and truncated input must not produce any plan.
				bad := ref.sha
				bad[0] ^= 1
				if _, p, e := parsePlan2855(ref.uuid, data, bad, nil); e == nil || p != nil {
					t.Fatal("bad input produced plan")
				}
			}
			for rep := 0; rep < 3; rep++ {
				for arm := 0; arm < 2; arm++ {
					fused := (rep+arm)%2 == 1
					for i, x := range cases {
						runtime.GC()
						var before, after runtime.MemStats
						runtime.ReadMemStats(&before)
						at := time.Now()
						var plan []bundleChunkDesc
						for j := 0; j < 128; j++ {
							var m manifestV1
							if fused {
								m, plan, e = parsePlan2855(x.uuid, x.data, x.sha, plan[:0])
							} else {
								m, e = parseBundleManifest(x.uuid, x.data, x.sha)
								if e == nil {
									plan, e = appendManifestChunks(plan[:0], m)
								}
							}
							must(e)
							if !reflect.DeepEqual(m, x.want) || !slices.Equal(plan, x.plan) {
								t.Fatal("exact manifest/plan difference", mode, i)
							}
						}
						elapsed := time.Since(at)
						runtime.ReadMemStats(&after)
						t.Logf("paired native %s fixture=%d fused=%v rep=%d calls=128 wall=%s alloc=%d", mode, i, fused, rep, elapsed, after.TotalAlloc-before.TotalAlloc)
					}
				}
			}
			v, e := s.Verify(true)
			must(e)
			if !v.OK() {
				t.Fatal(v.Issues)
			}
		})
	}
}
