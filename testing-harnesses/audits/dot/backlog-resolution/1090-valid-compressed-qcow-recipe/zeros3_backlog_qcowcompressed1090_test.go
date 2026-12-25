package main

import (
	"bytes"
	"compress/zlib"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"testing"
	"time"
)

type cluster1090 struct {
	Guest, Host int64
	Stream      string
	StreamBytes int    `json:"stream_bytes"`
	StreamSHA   string `json:"stream_sha"`
	PlainSHA    string `json:"plain_sha"`
	Sectors     int
}
type image1090 struct {
	Name, File string
	HostSHA    string `json:"host_sha"`
	HostBytes  int    `json:"host_bytes"`
	Clusters   []cluster1090
}

func TestBacklogQcowCompressed1090(t *testing.T) {
	w := os.Getenv("ZEROS3_BACKLOG_1090_ROOT")
	p := filepath.Join(w, "qcowcompressed1090-study")
	b, e := os.ReadFile(filepath.Join(p, "receipts.json"))
	if e != nil {
		t.Fatal(e)
	}
	var images []image1090
	if e = json.Unmarshal(b, &images); e != nil || len(images) != 4 {
		t.Fatal(e, len(images))
	}
	raw, e := os.ReadFile("/tmp/zs-imageformats1088/ext2.raw")
	if e != nil || fmt.Sprintf("%x", sha256.Sum256(raw)) != "a6c2f0e39afe6c6ab432ca5465349fcefe8dc944398e97b2d957d3f89dbb5d80" {
		t.Fatal("raw", e)
	}
	for _, im := range images {
		t.Run(im.Name, func(t *testing.T) {
			host, e := os.ReadFile(filepath.Join("/tmp/zs-qcow1090-corpus", im.File))
			if e != nil || len(host) != im.HostBytes || fmt.Sprintf("%x", sha256.Sum256(host)) != im.HostSHA {
				t.Fatal("fixture physical", e)
			}
			opaque := bytes.Clone(host)
			restoredStreams := make([][]byte, len(im.Clusters))
			var streamBytes, units, skelBytes, recipeBytes int
			var encode, replay time.Duration
			for i, c := range im.Clusters {
				p, e := os.ReadFile(filepath.Join("/tmp/zs-qcow1090-corpus", c.Stream))
				if e != nil || len(p) != c.StreamBytes || fmt.Sprintf("%x", sha256.Sum256(p)) != c.StreamSHA || !bytes.Equal(p, host[c.Host:c.Host+int64(len(p))]) {
					t.Fatal("stream identity", e)
				}
				plain := raw[c.Guest : c.Guest+65536]
				if fmt.Sprintf("%x", sha256.Sum256(plain)) != c.PlainSHA {
					t.Fatal("cluster")
				}
				sink := &realSink1057{sha: sha256.New()}
				at := time.Now()
				st, rest, e := repIREncodeStream(bytes.NewReader(p), repIRStreamConfig{Target: 64 << 10, Profile: repIRAutoProfile, Mode: "fast", Workers: 1, ProbeFirst: 1, ProbeEvery: 256}, sink)
				encode += time.Since(at)
				if e != nil || len(rest) != 0 || st.StreamLen != int64(len(p)) || sink.n != 65536 || fmt.Sprintf("%x", sink.sha.Sum(nil)) != c.PlainSHA {
					t.Fatal("native raw proof", e)
				}
				var out bytes.Buffer
				at = time.Now()
				e = repIRReconstructStream(&out, st.Skeleton, func(j int) ([]byte, error) {
					if j < 0 || j >= len(sink.units) {
						return nil, fmt.Errorf("unit")
					}
					return sink.units[j], nil
				}, bytes.NewReader(plain), repIRStreamDecodeOptions{Workers: 1})
				replay += time.Since(at)
				if e != nil || !bytes.Equal(out.Bytes(), p) {
					t.Fatal("exact native replay", e)
				}
				restoredStreams[i] = bytes.Clone(out.Bytes())
				clear(opaque[c.Host : c.Host+int64(len(p))])
				streamBytes += len(p)
				units += len(sink.units)
				skelBytes += len(st.Skeleton)
				recipeBytes += int(sink.desc)
			}
			var z bytes.Buffer
			zw := zlib.NewWriter(&z)
			if _, e = zw.Write(opaque); e != nil {
				t.Fatal(e)
			}
			if e = zw.Close(); e != nil {
				t.Fatal(e)
			}
			zr, e := zlib.NewReader(bytes.NewReader(z.Bytes()))
			if e != nil {
				t.Fatal(e)
			}
			restored, e := io.ReadAll(io.LimitReader(zr, int64(im.HostBytes)+1))
			zr.Close()
			if e != nil || len(restored) != im.HostBytes {
				t.Fatal(e)
			}
			for i, c := range im.Clusters {
				copy(restored[c.Host:c.Host+int64(len(restoredStreams[i]))], restoredStreams[i])
			}
			if fmt.Sprintf("%x", sha256.Sum256(restored)) != im.HostSHA || !bytes.Equal(restored, host) {
				t.Fatal("full host reconstructed")
			}
			// Explicit metadata charge: native skeleton/units plus 64B per cluster for location/length/identity and 64B root.
			total := z.Len() + skelBytes + recipeBytes + 64*(len(im.Clusters)+1)
			t.Logf("qcowcompressed1090 name=%s clusters=%d source_stream_bytes=%d skeleton_bytes=%d units=%d descriptor_bytes=%d opaque_zlib=%d estimated_complete_recipe=%d host_bytes=%d encode_ns=%d replay_ns=%d", im.Name, len(im.Clusters), streamBytes, skelBytes, units, recipeBytes, z.Len(), total, im.HostBytes, encode.Nanoseconds(), replay.Nanoseconds())
		})
	}
}
