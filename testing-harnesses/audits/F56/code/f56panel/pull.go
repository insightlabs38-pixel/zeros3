// pull.go: consumers of a stored image, over an existing store (-existing) served by -bin.
//
//	f56panel pull -bin ZEROS3 -arm LABEL -work DIR -out FILE -layout OCI_LAYOUT -keys named|reg -existing STORE
//	              [-images N] [-reps 3] [-files 24]
//
// For the newest -images images: every gzip layer is fetched the ways an unpacking consumer can fetch it, each checked
// against the image config's DiffID: "gz" GETs the blob, checks its digest and gunzips it in this process; "dec"
// GETs the decoded view (/_zeros3/v1/decoded) and hashes it. Arms alternate, -reps rounds after one cold round (server
// restarted, page cache dropped). Then "files": the tar index of every layer of the newest image, and -files regular
// files chosen by seed (plus the largest) read by one decoded range each, every one compared with the bytes in the
// layer. Rows: per fetch, wall, bytes, server and client CPU.
package main

import (
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"math/rand"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"syscall"
	"time"
)

func selfCPU() float64 {
	var ru syscall.Rusage
	syscall.Getrusage(syscall.RUSAGE_SELF, &ru)
	return float64(ru.Utime.Sec+ru.Stime.Sec) + float64(ru.Utime.Usec+ru.Stime.Usec)/1e6
}

type layerRef struct {
	key, file, digest, diffid string
	size                      int64
}

func imageLayers(im pImage, keys string) []layerRef {
	var cfg struct {
		Rootfs struct {
			DiffIDs []string `json:"diff_ids"`
		} `json:"rootfs"`
	}
	b, err := os.ReadFile(blobFile(im.layout, im.Config))
	must(err)
	must(json.Unmarshal(b, &cfg))
	bl, _ := blobsOf(im, keys)
	var out []layerRef
	for i, l := range im.Layers {
		if !strings.Contains(l.MediaType, "gzip") || l.Size < 1<<20 {
			continue
		}
		out = append(out, layerRef{bl[i].key, bl[i].file, l.Digest, cfg.Rootfs.DiffIDs[i], l.Size})
	}
	return out
}

func decodedQ(key string, extra ...string) url.Values {
	q := url.Values{"bucket": {bucket}, "key": {key}}
	for i := 0; i+1 < len(extra); i += 2 {
		q.Set(extra[i], extra[i+1])
	}
	return q
}

func pullMain(args []string) {
	fs := flag.NewFlagSet("pull", flag.ExitOnError)
	bin := fs.String("bin", "", "")
	arm := fs.String("arm", "", "")
	work := fs.String("work", "", "")
	out := fs.String("out", "", "")
	layouts := fs.String("layout", "", "")
	keys := fs.String("keys", "named", "")
	existing := fs.String("existing", "", "")
	nimg := fs.Int("images", 1, "")
	reps := fs.Int("reps", 3, "")
	nfiles := fs.Int("files", 24, "")
	arms := fs.String("arms", "gz,dec", "")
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
		row["arm"], row["lane"] = *arm, "pull"
		b, _ := json.Marshal(row)
		of.Write(append(b, '\n'))
	}
	ims := loadImages(*layouts)
	ims = ims[max(0, len(ims)-*nimg):]
	var ls []layerRef
	for _, im := range ims {
		ls = append(ls, imageLayers(im, *keys)...)
	}
	fetch := func(how string, l layerRef, round int) {
		s0, c0, t0 := srv.usage().cpu, selfCPU(), time.Now()
		var wire int64
		var got string
		switch how {
		case "gz":
			c, b, err := do("GET", "/"+bucket+"/"+l.key, nil, nil, "", "")
			must(err)
			if c != 200 || "sha256:"+sum(b) != l.digest {
				must(fmt.Errorf("gz %s: %d not exact", l.key, c))
			}
			wire = int64(len(b))
			zr, err := gzip.NewReader(bytes.NewReader(b))
			must(err)
			h := sha256.New()
			_, err = io.Copy(h, zr)
			must(err)
			got = "sha256:" + hex.EncodeToString(h.Sum(nil))
		case "dec":
			c, b, err := do("GET", zeros3Decoded, decodedQ(l.key), nil, "", "")
			must(err)
			if c != 200 {
				must(fmt.Errorf("dec %s: %d %.200s", l.key, c, b))
			}
			wire = int64(len(b))
			got = "sha256:" + sum(b)
		}
		if got != l.diffid {
			must(fmt.Errorf("%s %s: DiffID %s, want %s", how, l.key, got, l.diffid))
		}
		emit(map[string]any{"phase": "fetch", "how": how, "key": l.key, "round": round, "gz": l.size, "wire": wire,
			"wall_ms": float64(time.Since(t0).Microseconds()) / 1e3, "server_cpu": srv.usage().cpu - s0, "client_cpu": selfCPU() - c0})
	}
	hows := strings.Split(*arms, ",")
	srv.start()
	for _, h := range hows { // cold: each arm on a fresh process with the page cache dropped
		srv.stop()
		dropCaches()
		srv.start()
		for _, l := range ls {
			fetch(h, l, 0)
		}
	}
	for round := 1; round <= *reps; round++ { // warm, interleaved, the order alternating
		order := append([]string(nil), hows...)
		if round%2 == 0 {
			sort.Sort(sort.Reverse(sort.StringSlice(order)))
		}
		for _, l := range ls {
			for _, h := range order {
				fetch(h, l, round)
			}
		}
	}
	// files of the newest image
	nl := imageLayers(ims[len(ims)-1], *keys)
	type ent struct {
		Name   string
		Type   string
		Size   int64
		Offset int64
	}
	rng := rand.New(rand.NewSource(56))
	srv.stop()
	dropCaches()
	srv.start()
	type pick struct {
		l   layerRef
		e   ent
		raw []byte
	}
	var picks []pick
	for _, l := range nl {
		s0, t0 := srv.usage().cpu, time.Now()
		c, b, iw := doIndex(decodedQ(l.key, "index", "tar"))
		if c != 200 {
			must(fmt.Errorf("index %s: %d %.200s", l.key, c, b))
		}
		var idx struct {
			Size    int64
			Entries []ent
		}
		must(json.Unmarshal(b, &idx))
		emit(map[string]any{"phase": "index", "key": l.key, "entries": len(idx.Entries), "json": len(b), "wire": iw, "wall_ms": float64(time.Since(t0).Microseconds()) / 1e3, "server_cpu": srv.usage().cpu - s0})
		// the plaintext of the layer, from the blob in the layout, is the oracle
		blob, err := os.ReadFile(l.file)
		must(err)
		zr, err := gzip.NewReader(bytes.NewReader(blob))
		must(err)
		plain, err := io.ReadAll(zr)
		must(err)
		var regs []ent
		var biggest ent
		for _, e := range idx.Entries {
			if e.Offset >= 0 && e.Size > 0 {
				regs = append(regs, e)
				if e.Size > biggest.Size {
					biggest = e
				}
			}
		}
		for i := 0; i < *nfiles/len(nl) && len(regs) > 0; i++ {
			e := regs[rng.Intn(len(regs))]
			picks = append(picks, pick{l, e, plain[e.Offset : e.Offset+e.Size]})
		}
		picks = append(picks, pick{l, biggest, plain[biggest.Offset : biggest.Offset+biggest.Size]})
	}
	srv.stop()
	dropCaches()
	srv.start()
	for _, p := range picks {
		s0, t0 := srv.usage().cpu, time.Now()
		c, b, err := do("GET", zeros3Decoded, decodedQ(p.l.key), nil, "", fmt.Sprintf("bytes=%d-%d", p.e.Offset, p.e.Offset+p.e.Size-1))
		must(err)
		if c != 206 || !bytes.Equal(b, p.raw) {
			must(fmt.Errorf("file %s in %s: %d not exact", p.e.Name, p.l.key, c))
		}
		emit(map[string]any{"phase": "file", "key": p.l.key, "name": p.e.Name, "size": p.e.Size, "offset": p.e.Offset,
			"wall_ms": float64(time.Since(t0).Microseconds()) / 1e3, "server_cpu": srv.usage().cpu - s0})
	}
	srv.stop()
	os.RemoveAll(filepath.Join(*work, "store"))
}

const zeros3Decoded = "/_zeros3/v1/decoded"

// doIndex GETs an index of the decoded view accepting gzip: the body as sent (wire) and decoded.
func doIndex(q url.Values) (int, []byte, int64) {
	extraHeaders = map[string]string{"Accept-Encoding": "gzip"}
	c, b, err := do("GET", zeros3Decoded, q, nil, "", "")
	extraHeaders = nil
	must(err)
	wire := int64(len(b))
	if len(b) > 2 && b[0] == 0x1f && b[1] == 0x8b {
		zr, err := gzip.NewReader(bytes.NewReader(b))
		must(err)
		b, err = io.ReadAll(zr)
		must(err)
	}
	return c, b, wire
}

func copyTree(src, dst string) error {
	os.RemoveAll(dst)
	return exec.Command("cp", "-a", src, dst).Run()
}
