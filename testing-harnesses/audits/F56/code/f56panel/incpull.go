// incpull.go: a consumer that already unpacked the image before pulls the next one.
//
//	f56panel incpull -bin ZEROS3 -arm LABEL -work DIR -out FILE -layout OCI_LAYOUT -keys named -existing STORE
//	                 [-from N] [-reps 2]
//
// The client holds the files of image N-1 (its previous pull: the layers of the layout, decoded here as its oracle)
// and pulls image N. "gz": every layer blob it does not hold by digest, as a registry client does, checked and
// gunzipped, and its DiffID checked. "inc": a layer whose DiffID it holds is skipped; for the others it GETs the tar
// index (file digests) and the skeleton, fetches the files it does not hold by decoded ranges (adjacent ones in one
// range), rebuilds the stream and checks the DiffID. Rows: wire bytes, requests, wall, server and client CPU, plus
// what the fetched data would be as gzip -1 (wire if the responses were compressed: a model) and, for comparison
// only, the per-file gzip -6 sizes of the missing files (what a zstd:chunked or eStargz pull of other blobs, with
// other digests, would fetch: a model).
package main

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"
)

type ixEntry struct {
	Name   string
	Size   int64
	Offset int64
	SHA256 string
}

func gzSize(b []byte, level int) int64 {
	var z bytes.Buffer
	w, _ := gzip.NewWriterLevel(&z, level)
	w.Write(b)
	w.Close()
	return int64(z.Len())
}

func incpullMain(args []string) {
	fs := flag.NewFlagSet("incpull", flag.ExitOnError)
	bin := fs.String("bin", "", "")
	arm := fs.String("arm", "", "")
	work := fs.String("work", "", "")
	out := fs.String("out", "", "")
	layouts := fs.String("layout", "", "")
	keys := fs.String("keys", "named", "")
	existing := fs.String("existing", "", "")
	from := fs.Int("from", -1, "index of the image pulled (its predecessor is held); -1: the last")
	reps := fs.Int("reps", 2, "")
	held := fs.String("held", "", "LAYOUT:N: the client holds image N of another layout instead of the predecessor (control c-cross)")
	fs.Parse(args)
	must(os.RemoveAll(*work))
	must(os.MkdirAll(*work, 0o755))
	must(copyTree(*existing, filepath.Join(*work, "store")))
	lf, err := os.Create(filepath.Join(*work, "server.log"))
	must(err)
	srv = &server{sys: "zeros3", bin: *bin, store: filepath.Join(*work, "store"), log: lf}
	of, err := os.OpenFile(*out, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	must(err)
	emit := func(row map[string]any) {
		row["arm"], row["lane"] = *arm, "incpull"
		b, _ := json.Marshal(row)
		of.Write(append(b, '\n'))
	}
	ims := loadImages(*layouts)
	n := *from
	if n < 0 {
		n = len(ims) - 1
	}
	cur := ims[n]
	var prev pImage
	if *held != "" {
		hl, hn, _ := strings.Cut(*held, ":")
		hims := loadImages(hl)
		k, err := strconv.Atoi(hn)
		must(err)
		prev = hims[k]
	} else {
		prev = ims[n-1]
	}
	// the client's state: blob and DiffID digests it holds, and its files by digest
	heldBlob, heldDiff, files := map[string]bool{}, map[string]bool{}, map[string][]byte{}
	for _, l := range imageLayers(prev, *keys) {
		heldBlob[l.digest], heldDiff[l.diffid] = true, true
		blob, err := os.ReadFile(l.file)
		must(err)
		zr, err := gzip.NewReader(bytes.NewReader(blob))
		must(err)
		tarFiles(zr, func(sha string, b []byte) { files[sha] = b })
	}
	srv.start()
	for rep := 0; rep < *reps; rep++ {
		srv.stop()
		dropCaches()
		srv.start()
		for _, how := range []string{"gz", "inc"} {
			for _, l := range imageLayers(cur, *keys) {
				s0, c0, t0 := srv.usage().cpu, selfCPU(), time.Now()
				var wire, reqs, fetched, model1, chunked int64
				var gz1, gz6 [][]byte // bytes the models price, after the measured part
				skipped := false
				switch how {
				case "gz":
					if heldBlob[l.digest] {
						skipped = true
						break
					}
					c, b, err := do("GET", "/"+bucket+"/"+l.key, nil, nil, "", "")
					must(err)
					reqs++
					if c != 200 || "sha256:"+sum(b) != l.digest {
						must(fmt.Errorf("gz %s: %d not exact", l.key, c))
					}
					wire = int64(len(b))
					zr, err := gzip.NewReader(bytes.NewReader(b))
					must(err)
					h := sha256.New()
					_, err = io.Copy(h, zr)
					must(err)
					if "sha256:"+hex.EncodeToString(h.Sum(nil)) != l.diffid {
						must(fmt.Errorf("gz %s: DiffID differs", l.key))
					}
				case "inc":
					if heldDiff[l.diffid] {
						skipped = true
						break
					}
					c, b, iw := doIndex(decodedQ(l.key, "index", "tar"))
					if c != 200 {
						must(fmt.Errorf("index %s: %d %.200s", l.key, c, b))
					}
					reqs++
					wire += iw
					var idx struct {
						Size    int64
						Entries []ixEntry
					}
					must(json.Unmarshal(b, &idx))
					c, skel, sw := doIndex(decodedQ(l.key, "index", "skeleton"))
					if c != 200 {
						must(fmt.Errorf("skeleton %s: %d", l.key, c))
					}
					reqs++
					wire += sw
					model1 += iw + sw // sent compressed already
					gz6 = append(gz6, b) // a TOC of about the index's size
					// missing files, joined into ranges when the gap between them is at most 4 KiB
					var miss []ixEntry
					for _, e := range idx.Entries {
						if e.Offset >= 0 && e.Size > 0 && files[e.SHA256] == nil {
							miss = append(miss, e)
						}
					}
					sort.Slice(miss, func(i, j int) bool { return miss[i].Offset < miss[j].Offset })
					got := map[string][]byte{}
					for i := 0; i < len(miss); {
						j, end := i, miss[i].Offset+miss[i].Size
						for j+1 < len(miss) && miss[j+1].Offset-end <= 4096 {
							j++
							end = miss[j].Offset + miss[j].Size
						}
						a := miss[i].Offset
						c, b, err := do("GET", zeros3Decoded, decodedQ(l.key), nil, "", fmt.Sprintf("bytes=%d-%d", a, end-1))
						must(err)
						if c != 206 || int64(len(b)) != end-a {
							must(fmt.Errorf("range %s: %d", l.key, c))
						}
						reqs++
						wire += int64(len(b))
						fetched += int64(len(b))
						gz1 = append(gz1, b)
						for k := i; k <= j; k++ {
							d := b[miss[k].Offset-a : miss[k].Offset-a+miss[k].Size]
							got[miss[k].SHA256] = d
							gz6 = append(gz6, d)
						}
						i = j + 1
					}
					// rebuild and prove
					h := sha256.New()
					at := int64(0)
					var plain int64
					for _, e := range idx.Entries {
						if e.Offset < 0 {
							continue
						}
						k := e.Offset - plain
						h.Write(skel[at : at+k])
						at += k
						d := files[e.SHA256]
						if d == nil {
							d = got[e.SHA256]
						}
						if d == nil && e.Size > 0 {
							must(fmt.Errorf("%s: file %s neither held nor fetched", l.key, e.Name))
						}
						h.Write(d)
						plain = e.Offset + e.Size
					}
					h.Write(skel[at:])
					if "sha256:"+hex.EncodeToString(h.Sum(nil)) != l.diffid {
						must(fmt.Errorf("inc %s: rebuilt stream differs from the DiffID", l.key))
					}
				}
				wall, scpu, ccpu := float64(time.Since(t0).Microseconds())/1e3, srv.usage().cpu-s0, selfCPU()-c0
				for _, b := range gz1 {
					model1 += gzSize(b, 1)
				}
				for _, b := range gz6 {
					chunked += gzSize(b, 6)
				}
				emit(map[string]any{"phase": "incpull", "how": how, "rep": rep, "key": l.key, "gz": l.size, "skipped": skipped,
					"wire": wire, "reqs": reqs, "fetched": fetched, "wire_gz1_model": model1, "chunked_model": chunked,
					"wall_ms": wall, "server_cpu": scpu, "client_cpu": ccpu})
			}
		}
	}
	srv.stop()
	os.RemoveAll(filepath.Join(*work, "store"))
}

// tarFiles calls f with the SHA-256 and bytes of every regular file of a tar stream.
func tarFiles(r io.Reader, f func(string, []byte)) {
	tr := tarNewReader(r)
	for {
		h, err := tr.Next()
		if err == io.EOF {
			return
		}
		must(err)
		if h.Typeflag != '0' && h.Typeflag != 0 {
			continue
		}
		b, err := io.ReadAll(tr)
		must(err)
		f(sum(b), b)
	}
}

func tarNewReader(r io.Reader) *tar.Reader { return tar.NewReader(r) }
