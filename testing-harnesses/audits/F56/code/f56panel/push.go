// push.go: F56 lanes over the panel's S3 client and server control.
//
//	f56panel -bin ZEROS3 -arm LABEL -work DIR -out FILE -layout OCI_LAYOUT[,OCI_LAYOUT] -keys reg|named
//	         [-online] [-serve-flags "..."] [-reads] [-quiet] [-clean]
//
// push: the images of images.jsonl (in file order) are pushed one after another the way a registry client does:
// every blob that the store does not hold yet (HEAD by key) is PUT, layers first, then config, manifest and the
// index. keys=reg stores blobs where the distribution registry's storage driver puts them
// (docker/registry/v2/blobs/sha256/<2>/<hex>/data, plus the repository's link files); keys=named stores each
// blob under <repo>/<tag>/<role>, the name an application could give it. After each image: converge (with -online)
// and record allocated bytes. Then the panel's quiet period, a fresh-process read-back of every blob (whole, 4 KiB
// and 1 MiB ranges, each compared with the blob's bytes) and verify -deep.
package main

import (
	"bufio"
	"encoding/json"
	"flag"
	"fmt"
	"math/rand"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

type pImage struct {
	Repo, Tag, Top, Manifest, Config string
	Layers                           []struct {
		Digest    string
		Size      int64
		MediaType string
	}
	layout string
}

func loadImages(layouts string) []pImage {
	var ims []pImage
	for _, l := range strings.Split(layouts, ",") {
		f, err := os.Open(filepath.Join(l, "images.jsonl"))
		must(err)
		sc := bufio.NewScanner(f)
		sc.Buffer(make([]byte, 1<<20), 1<<24)
		for sc.Scan() {
			var im pImage
			must(json.Unmarshal(sc.Bytes(), &im))
			im.layout = l
			ims = append(ims, im)
		}
		f.Close()
	}
	return ims
}

func blobFile(layout, d string) string { return filepath.Join(layout, "blobs", "sha256", strings.TrimPrefix(d, "sha256:")) }

type pBlob struct{ key, file, role string }

// blobsOf lists an image's blobs in push order with their keys, and the small link objects a registry writes.
func blobsOf(im pImage, keys string) (bl []pBlob, links map[string][]byte) {
	links = map[string][]byte{}
	key := func(d, role string) string {
		hx := strings.TrimPrefix(d, "sha256:")
		if keys == "reg" {
			return "docker/registry/v2/blobs/sha256/" + hx[:2] + "/" + hx + "/data"
		}
		return im.Repo + "/" + im.Tag + "/" + role
	}
	for i, l := range im.Layers {
		bl = append(bl, pBlob{key(l.Digest, fmt.Sprintf("layer%d", i)), blobFile(im.layout, l.Digest), "layer"})
		if keys == "reg" {
			links["docker/registry/v2/repositories/"+im.Repo+"/_layers/sha256/"+strings.TrimPrefix(l.Digest, "sha256:")+"/link"] = []byte(l.Digest)
		}
	}
	bl = append(bl, pBlob{key(im.Config, "config"), blobFile(im.layout, im.Config), "config"})
	bl = append(bl, pBlob{key(im.Manifest, "manifest"), blobFile(im.layout, im.Manifest), "manifest"})
	if im.Top != im.Manifest {
		bl = append(bl, pBlob{key(im.Top, "index"), blobFile(im.layout, im.Top), "index"})
	}
	if keys == "reg" {
		top := strings.TrimPrefix(im.Top, "sha256:")
		links["docker/registry/v2/repositories/"+im.Repo+"/_manifests/revisions/sha256/"+top+"/link"] = []byte(im.Top)
		links["docker/registry/v2/repositories/"+im.Repo+"/_manifests/tags/"+im.Tag+"/current/link"] = []byte(im.Top)
	}
	return
}

func exists(k string) bool {
	c, _, err := do("HEAD", "/"+bucket+"/"+k, nil, nil, "", "")
	must(err)
	return c == 200
}

func main() {
	if len(os.Args) > 2 && os.Args[1] == "s3" { // s3 METHOD /bucket/key [FILE]: one signed request, body from FILE, response to stdout
		var body []byte
		if len(os.Args) > 4 {
			b, err := os.ReadFile(os.Args[4])
			must(err)
			body = b
		}
		path, rawq, _ := strings.Cut(os.Args[3], "?")
		qv, err := url.ParseQuery(rawq)
		must(err)
		c, out, err := do(os.Args[2], path, qv, body, "", os.Getenv("F56_RANGE"))
		must(err)
		os.Stdout.Write(out)
		fmt.Fprintln(os.Stderr, "status", c)
		return
	}
	if len(os.Args) > 1 && os.Args[1] == "incpull" {
		incpullMain(os.Args[2:])
		return
	}
	if len(os.Args) > 1 && os.Args[1] == "pull" {
		pullMain(os.Args[2:])
		return
	}
	if len(os.Args) > 1 && os.Args[1] == "s3panel" {
		os.Args = append(os.Args[:1], os.Args[2:]...)
		s3main()
		return
	}
	bin := flag.String("bin", "", "")
	arm := flag.String("arm", "", "")
	work := flag.String("work", "", "")
	out := flag.String("out", "", "")
	layouts := flag.String("layout", "", "")
	keys := flag.String("keys", "reg", "reg or named")
	online := flag.Bool("online", false, "")
	sf := flag.String("serve-flags", "", "")
	flag.BoolVar(&aged, "quiet", true, "")
	rd := flag.Bool("reads", true, "")
	clean := flag.Bool("clean", true, "")
	keep := flag.String("keep", "", "copy the final store here")
	existing := flag.String("existing", "", "read lane: serve this store (a copy is made in -work) and only read its blobs back")
	flag.Parse()
	must(os.RemoveAll(*work))
	must(os.MkdirAll(filepath.Join(*work, "store"), 0o755))
	if *existing != "" {
		os.RemoveAll(filepath.Join(*work, "store"))
		must(exec.Command("cp", "-a", *existing, filepath.Join(*work, "store")).Run())
	}
	lf, err := os.Create(filepath.Join(*work, "server.log"))
	must(err)
	flags := strings.Fields(*sf)
	if *online {
		flags = append(flags, "-maintenance", "optimize", "-maintenance-interval", "0", "-optimize-settle", "1s", "-maintenance-keep-versions", "0")
	}
	srv = &server{sys: "zeros3", bin: *bin, store: filepath.Join(*work, "store"), flags: flags, log: lf}
	of, err := os.OpenFile(*out, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	must(err)
	emit := func(row map[string]any) {
		row["arm"], row["keys"], row["layout"] = *arm, *keys, *layouts
		b, _ := json.Marshal(row)
		of.Write(append(b, '\n'))
		os.Stdout.Write(append(b, '\n'))
	}
	ims := loadImages(*layouts)
	srv.start()
	c, b, err := do("PUT", "/"+bucket, nil, nil, "", "")
	must(err)
	if c != 200 && *existing == "" {
		must(fmt.Errorf("create bucket %d %s", c, b))
	}
	cur := map[string]obj{}
	bodies := rangeOracle{}
	files := map[string]string{}
	var logical int64
	t0, u0 := time.Now(), srv.usage()
	if *existing != "" {
		for _, im := range ims {
			bl, _ := blobsOf(im, *keys)
			for _, x := range bl {
				d, err := os.ReadFile(x.file)
				must(err)
				cur[x.key], files[x.key] = obj{sum(d), len(d)}, x.file
			}
		}
		ims = nil
	}
	for e, im := range ims {
		bl, links := blobsOf(im, *keys)
		tp, up := time.Now(), srv.usage()
		var sent, skipped int64
		for _, x := range bl {
			if _, ok := cur[x.key]; ok || exists(x.key) {
				fi, _ := os.Stat(x.file)
				skipped += fi.Size()
				continue
			}
			data, err := os.ReadFile(x.file)
			must(err)
			o, err := put(x.key, data)
			must(err)
			cur[x.key], files[x.key] = o, x.file
			sent += int64(len(data))
		}
		lk := make([]string, 0, len(links))
		for k := range links {
			lk = append(lk, k)
		}
		sort.Strings(lk)
		for _, k := range lk {
			o, err := put(k, links[k])
			must(err)
			cur[k] = o
			bodies[k] = links[k]
		}
		logical += sent
		row := map[string]any{"phase": "push", "epoch": e, "image": im.Repo + ":" + im.Tag, "sent": sent, "skipped": skipped,
			"put_s": time.Since(tp).Seconds(), "put_cpu": srv.usage().cpu - up.cpu, "alloc_ingest": allocBy(srv.store)["total"]}
		if *online {
			t, u := time.Now(), srv.usage()
			n, _ := converge()
			row["maint_s"], row["maint_cpu"], row["passes"] = time.Since(t).Seconds(), srv.usage().cpu-u.cpu, n
		}
		row["alloc"], row["logical_total"] = allocBy(srv.store), logical
		emit(row)
	}
	row := map[string]any{"phase": "end", "objects": len(cur), "logical": logical, "s": time.Since(t0).Seconds(), "cpu": srv.usage().cpu - u0.cpu, "hwm": srv.usage().hwm, "alloc": allocBy(srv.store)}
	if *online && aged && *existing == "" {
		row["quiet"] = quiet()
	}
	if *existing == "" {
		emit(row)
	}
	if *rd {
		srv.stop()
		dropCaches()
		srv.start()
		var ks []string
		for k := range files {
			ks = append(ks, k)
			d, err := os.ReadFile(files[k])
			must(err)
			bodies[k] = d
		}
		sort.Strings(ks)
		u := srv.usage()
		first := readAll(ks, cur, 1)
		u1 := srv.usage()
		warm := readAll(ks, cur, 1)
		u2 := srv.usage()
		big := []string{}
		for _, k := range ks {
			if len(bodies[k]) > 1<<20 {
				big = append(big, k)
			}
		}
		r4 := readRanges(rand.New(rand.NewSource(56)), big, bodies, 300, 4096, 1)
		u3 := srv.usage()
		r1m := readRanges(rand.New(rand.NewSource(57)), big, bodies, 60, 1<<20, 1)
		u4 := srv.usage()
		sumf := func(d []float64) (t float64) {
			for _, x := range d {
				t += x
			}
			return
		}
		emit(map[string]any{"phase": "reads",
			"first_whole_s": sumf(first), "first_whole_cpu": u1.cpu - u.cpu, "first_p50_ms": pct(first, .5), "first_p95_ms": pct(first, .95),
			"warm_whole_s": sumf(warm), "warm_whole_cpu": u2.cpu - u1.cpu,
			"r4k_p50_ms": pct(r4, .5), "r4k_p95_ms": pct(r4, .95), "r4k_p99_ms": pct(r4, .99), "r4k_cpu": u3.cpu - u2.cpu,
			"r1m_p50_ms": pct(r1m, .5), "r1m_p95_ms": pct(r1m, .95), "r1m_cpu": u4.cpu - u3.cpu, "hwm": u4.hwm})
	}
	srv.stop()
	t := time.Now()
	o, err := exec.Command(*bin, "verify", "-store", srv.store, "-deep").CombinedOutput()
	emit(map[string]any{"phase": "verify-deep", "ok": err == nil, "wall_s": time.Since(t).Seconds(), "tail": string(o[max(0, len(o)-300):])})
	if *keep != "" {
		os.RemoveAll(*keep)
		must(exec.Command("cp", "-a", srv.store, *keep).Run())
	}
	if *clean {
		os.RemoveAll(filepath.Join(*work, "store"))
	}
}
