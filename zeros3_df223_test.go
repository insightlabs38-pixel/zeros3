package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"
)

// df223App is a small software project as a capsule would hold it: its sources, its build cache, the program built from
// them, and a registry with the images that carry the program.
type df223App struct {
	r            *df198Reg
	src, cache   *FileTree
	bin          *FileTree
	program      []byte
	images       []df198Image
	at           time.Time
	names        []string
	files        map[string][]byte
	cacheOutputs map[string][]byte // by action key
}

func df223New(t *testing.T) *df223App {
	t.Helper()
	a := &df223App{r: df198New(t, func(c *ociConfig) { c.RawReleases = 0 }), at: time.Unix(1700000000, 0), cacheOutputs: map[string][]byte{}}
	s := a.r.s
	a.src, a.cache, a.bin = df150New(t, s), df150New(t, s), df150New(t, s)
	a.names, a.files = df198Files(223, 40)
	return a
}

// release builds version v: one source changes, the cache gets the new actions, the program and an image of it are made and
// pushed as team/app:vN. The image's first layer is a base, the second the program.
func (a *df223App) release(t *testing.T, v int) df198Image {
	t.Helper()
	df219Put(t, a.src, "go.mod", []byte("module example.com/app\n\ngo 1.27\n"))
	df219Put(t, a.src, "main.go", fmt.Appendf(nil, "package main\n\nfunc main() { println(%d) }\n", v))
	df219Put(t, a.src, "lib/lib.go", []byte("package lib\n\nconst Name = \"lib\"\n"))
	df150Commit(t, a.src)
	a.program = bytes.Repeat(fmt.Appendf(nil, "ELF program of version %d|", v), 3000)
	for key, out := range map[string][]byte{"compile lib": []byte("lib archive"), fmt.Sprintf("compile main %d", v): fmt.Appendf(nil, "main archive %d", v), fmt.Sprintf("link %d", v): a.program} {
		a.cacheOutputs[key] = out
		action, id := sha256.Sum256([]byte(key)), sha256.Sum256(out)
		ad, an := buildName(action, 'a')
		od, on := buildName(id, 'd')
		df219Put(t, a.cache, ad+"/"+an, buildEntry(action, id, int64(len(out)), a.at.Add(time.Duration(v)*time.Hour).UnixNano()))
		df219Put(t, a.cache, od+"/"+on, out)
	}
	df219Put(t, a.cache, "README", []byte("This directory holds cached build artifacts from the Go build system.\n"))
	df150Commit(t, a.cache)
	df219Put(t, a.bin, "bin/app", a.program)
	df150Commit(t, a.bin)
	base := df198Tar(t, a.at, a.names[:20], a.files)
	app := df198Tar(t, a.at.Add(time.Duration(v)*time.Hour), []string{"usr/bin/app"}, map[string][]byte{"usr/bin/app": a.program})
	im := df198Make(t, base, app)
	a.r.push("team/app", fmt.Sprintf("v%d", v), im)
	a.r.settle()
	a.images = append(a.images, im)
	return im
}

var df223Roles = []ExperimentRole{
	{Member: "src", Role: "data"},
	{Member: "cache", Role: "gocache"},
	{Member: "bin", Role: "data", From: []string{"src", "cache"}, Builder: "go build ./..."},
	{Member: "image", Role: "image", From: []string{"bin"}},
}

func (a *df223App) take(t *testing.T, series string) *ExperimentResult {
	t.Helper()
	req := CaptureRequest{Version: 1, Series: series, Operation: newUUIDv7(), Experiment: &ExperimentRequest{}}
	if series == "" {
		req.Series, req.New, req.Name = newUUIDv7(), true, "release"
		for _, m := range []struct{ name, id string }{{"src", a.src.id}, {"cache", a.cache.id}, {"bin", a.bin.id}, {"image", a.r.cfg.Tree}} {
			req.Members = append(req.Members, CaptureMember{Name: m.name, Kind: "tree", ID: m.id})
		}
		req.Experiment.Roles = df223Roles
	}
	must2(a.r.s.CaptureTake(req, nil))
	x, err := a.r.s.ExperimentAt(req.Series, 0)
	mustOK(t, err)
	return x
}

func df223Ready(t *testing.T, what string, parts []ExpAvailable) {
	t.Helper()
	if len(parts) == 0 || slices.ContainsFunc(parts, func(a ExpAvailable) bool { return !a.Ready }) {
		t.Fatalf("%s: %+v", what, parts)
	}
}

// TestDF223Release: a release of a small project in one capsule: the image's references and closure, its blobs kept as
// recipes and rebuilt to be verified, the cache's actions, and what the program and the image were made of, checked where
// it can be (the program is in the image's layer). A second release shows what changed, and both stay while the registry moves on.
func TestDF223Release(t *testing.T) {
	a := df223New(t)
	s := a.r.s
	one := a.release(t, 1)
	x := a.take(t, "")
	img := df219Part(t, x, "image").Image
	if img == nil || img.Form != "registry" || len(img.Refs) != 1 || img.Refs[0].Repository != "team/app" || img.Refs[0].Tag != "v1" ||
		img.Refs[0].Digest != df198Sum(one.manifest) || img.Blobs != 4 || img.Recipes != 1 || img.Stored != 3 || img.Rebuilt != 0 {
		t.Fatalf("image: %+v", img)
	}
	want := int64(len(one.manifest) + len(one.config) + len(one.layers[0]) + len(one.layers[1]))
	if img.Bytes != want {
		t.Fatalf("closure of %d bytes, want %d", img.Bytes, want)
	}
	if c := df219Part(t, x, "cache").Cache; c == nil || c.Actions != 3 || c.Outputs != 3 || c.Unnamed != 0 || c.Bad != 0 {
		t.Fatalf("cache: %+v", c)
	}
	pb, pi := df219Part(t, x, "bin").Provenance, df219Part(t, x, "image").Provenance
	if pb == nil || pb.Builder != "go build ./..." || len(pb.Materials) != 2 || pb.Materials[0].Check != "recorded" || pb.Materials[0].Logical != df219Part(t, x, "src").Logical {
		t.Fatalf("program: %+v", pb)
	}
	if pi == nil || len(pi.Materials) != 1 || pi.Materials[0].Check != "contained" || pi.Materials[0].Files != 1 || pi.Materials[0].Found != 1 {
		t.Fatalf("image: %+v", pi)
	}
	v := must2(s.ExperimentShow(x.Series, 0, true))
	df223Ready(t, "show -verify", v.Available)

	// The second release: one source and the program change, the cache grows, the base layer stays.
	a.release(t, 2)
	y := a.take(t, x.Series)
	d := must2(s.ExperimentCompare(&x.ExperimentRecord, &y.ExperimentRecord))
	byMember := map[string]ExpMemberDiff{}
	for _, m := range d.Members {
		byMember[m.Member] = m
	}
	if m := byMember["image"]; m.Status != "changed" || m.Kept != 4 || m.Added != 3 || m.Removed != 0 {
		t.Fatalf("image: %+v", m) // kept: all of v1; added: a manifest, a configuration and the program's layer
	}
	if m := byMember["cache"]; m.Status != "changed" || m.Kept != 3 || m.Added != 2 {
		t.Fatalf("cache: %+v", m)
	}
	if m := byMember["src"]; m.Status != "changed" {
		t.Fatalf("src: %+v", m)
	}
	if n := len(df219Part(t, y, "image").Image.Refs); n != 2 {
		t.Fatalf("%d references", n)
	}

	// The registry moves on: v1 is removed and old generations retained away; the capsules keep theirs.
	a.r.want(202, "DELETE", "/v2/team/app/manifests/v1", nil)
	must2(s.FileTreeRetain(a.r.cfg.Tree, 1))
	if err := s.FileTreeDelete(a.r.cfg.Tree); !errors.Is(err, errVolumeBusy) {
		t.Fatalf("deleting the registry: %v", err)
	}
	if err := s.FileTreeDeleteGeneration(a.r.cfg.Tree, df219Part(t, x, "image").Generation); !errors.Is(err, errVolumeBusy) {
		t.Fatalf("deleting a held generation: %v", err)
	}
	for _, c := range []*ExperimentResult{x, y} {
		df223Ready(t, "after the registry moved", must2(s.ExperimentShow(c.Series, c.Generation, true)).Available)
	}
}

// TestDF223Layout: an export for consumers without zeros3. Every blob of the image is a file named by its digest, exactly
// the pushed bytes, though the store kept the base layer as a recipe (the program's layer compresses too well to have one); check finds the same meaning from the directory alone,
// and refuses a damaged blob. A restore in the registry's own form is verified by rebuilding.
func TestDF223Layout(t *testing.T) {
	a := df223New(t)
	s := a.r.s
	one := a.release(t, 1)
	x := a.take(t, "")
	out := filepath.Join(t.TempDir(), "release")
	res := must2(s.ExperimentExportLayout(x.Series, 0, out))
	df223Ready(t, "export", res.Parts)
	for _, b := range append([][]byte{one.manifest, one.config}, one.layers...) {
		got, err := os.ReadFile(filepath.Join(out, "image", ociPathOf(ociBlobDir, df198Sum(b))))
		if err != nil || !bytes.Equal(got, b) {
			t.Fatalf("blob %s: %v", df198Sum(b), err)
		}
	}
	if b, err := os.ReadFile(filepath.Join(out, "image", "oci-layout")); err != nil || string(b) != expLayoutText {
		t.Fatalf("oci-layout: %s %v", b, err)
	}
	if ents, _ := os.ReadDir(filepath.Join(out, "image")); len(ents) != 3 { // oci-layout, index.json, blobs: nothing of zeros3
		t.Fatalf("%v", ents)
	}
	if b, _ := os.ReadFile(filepath.Join(out, "cache", "README")); len(b) == 0 {
		t.Fatal("the cache is not a GOCACHE")
	}
	var st []map[string]any
	for l := range strings.Lines(string(must2(os.ReadFile(filepath.Join(out, expStatements))))) {
		var m map[string]any
		mustOK(t, json.Unmarshal([]byte(l), &m))
		st = append(st, m)
	}
	if len(st) != 2 || st[1]["_type"] != "https://in-toto.io/Statement/v1" || st[1]["predicateType"] != "https://slsa.dev/provenance/v1" {
		t.Fatalf("%v", st)
	}
	if subj := st[1]["subject"].([]any)[0].(map[string]any); subj["name"] != "team/app:v1" || subj["digest"].(map[string]any)["sha256"] != strings.TrimPrefix(df198Sum(one.manifest), "sha256:") {
		t.Fatalf("subject %v", subj)
	}

	// The directory alone, as `check` reads it, and once damaged.
	rec := &ExperimentRecord{}
	mustOK(t, json.Unmarshal(must2(os.ReadFile(filepath.Join(out, experimentFile))), rec))
	parts, all := ExperimentCheckDir(rec, out)
	if !all {
		t.Fatalf("check: %+v", parts)
	}
	layer := filepath.Join(out, "image", ociPathOf(ociBlobDir, df198Sum(one.layers[1])))
	b := must2(os.ReadFile(layer))
	b[len(b)/2] ^= 1
	mustOK(t, os.WriteFile(layer, b, 0o644))
	if parts, all := ExperimentCheckDir(rec, out); all || parts[3].Data == "verified" {
		t.Fatalf("a damaged blob: %+v", parts)
	}
	mustOK(t, os.Remove(layer))
	if parts, all := ExperimentCheckDir(rec, out); all || parts[3].Ready {
		t.Fatalf("a missing blob: %+v", parts)
	}
	// Restored in the registry's form, layers and recipes: verified by rebuilding each blob.
	back := filepath.Join(t.TempDir(), "restored")
	r := must2(s.ExperimentRestore(x.Series, 0, back, false))
	df223Ready(t, "restore", r.Parts)
	recipe := filepath.Join(back, "image", ociPathOf(ociReplayDir, df198Sum(one.layers[0])))
	rb := must2(os.ReadFile(recipe))
	rb[len(rb)-1] ^= 0x40 // in the last unit or trailer: the blob no longer follows
	mustOK(t, os.WriteFile(recipe, rb, 0o644))
	if parts, all := ExperimentCheckDir(&x.ExperimentRecord, back); all || parts[3].Ready {
		t.Fatalf("a damaged recipe: %+v", parts)
	}
	if _, err := s.ExperimentExportLayout(x.Series, 0, out); err == nil {
		t.Fatal("an export over a directory that exists")
	}
}

// TestDF223Refused: what a capsule does not take: an image whose closure lacks a blob, a cache whose action lacks its output,
// materials that are no parts; and provenance that the files do not bear out is said so.
func TestDF223Refused(t *testing.T) {
	a := df223New(t)
	s := a.r.s
	one := a.release(t, 1)
	take := func(roles []ExperimentRole, ids map[string]string) (*ExperimentResult, error) {
		req := CaptureRequest{Version: 1, Series: newUUIDv7(), New: true, Operation: newUUIDv7(), Name: "r", Experiment: &ExperimentRequest{Roles: roles}}
		for _, m := range []string{"bin", "cache", "image", "src"} {
			req.Members = append(req.Members, CaptureMember{Name: m, Kind: "tree", ID: ids[m]})
		}
		if _, err := s.CaptureTake(req, nil); err != nil {
			return nil, err
		}
		return s.ExperimentAt(req.Series, 0)
	}
	all := map[string]string{"src": a.src.id, "cache": a.cache.id, "bin": a.bin.id, "image": a.r.cfg.Tree}
	if _, err := take([]ExperimentRole{{Member: "bin", Role: "data", From: []string{"nothing"}}}, all); !errors.Is(err, errVolumeArgument) {
		t.Fatalf("a material that is no member: %v", err)
	}
	if _, err := take([]ExperimentRole{{Member: "bin", Role: "data", From: []string{"src"}}}, all); !errors.Is(err, errVolumeArgument) {
		t.Fatalf("a material without a role: %v", err)
	}
	// An image said to be made of the sources holds none of them: recorded, and said so.
	x, err := take([]ExperimentRole{{Member: "src", Role: "data"}, {Member: "image", Role: "image", From: []string{"src"}}}, all)
	mustOK(t, err)
	if m := df219Part(t, x, "image").Provenance.Materials[0]; m.Check != "not contained" || m.Files != 3 || m.Found != 0 {
		t.Fatalf("%+v", m)
	}
	// A registry that lost the recipe of its base layer, and a cache that lost an output.
	reg, err := s.FileTreeOpen(a.r.cfg.Tree, 0)
	mustOK(t, err)
	mustOK(t, reg.Remove(ociPathOf(ociReplayDir, df198Sum(one.layers[0]))))
	df150Commit(t, reg)
	reg.Close()
	if _, err := take([]ExperimentRole{{Member: "image", Role: "image"}}, all); !errors.Is(err, errVolumeArgument) || !strings.Contains(err.Error(), "not there") {
		t.Fatalf("an incomplete closure: %v", err)
	}
	id := sha256.Sum256(a.cacheOutputs["compile lib"])
	od, on := buildName(id, 'd')
	mustOK(t, a.cache.Remove(od+"/"+on))
	df150Commit(t, a.cache)
	if _, err := take([]ExperimentRole{{Member: "cache", Role: "gocache"}}, all); !errors.Is(err, errVolumeArgument) {
		t.Fatalf("a cache without an output: %v", err)
	}
}

// TestDF223Server: a release capsule made through a running server: roles and materials travel in the request, the
// record read by S3 names is the store's, and the closure and actions are compared by their lists there too.
func TestDF223Server(t *testing.T) {
	a := df223New(t)
	a.release(t, 1)
	cfg := a.r.cfg.Peer
	req := CaptureRequest{Version: 1, Series: newUUIDv7(), New: true, Operation: newUUIDv7(), Name: "release", Experiment: &ExperimentRequest{Roles: df223Roles}}
	for _, m := range []struct{ name, id string }{{"src", a.src.id}, {"cache", a.cache.id}, {"bin", a.bin.id}, {"image", a.r.cfg.Tree}} {
		req.Members = append(req.Members, CaptureMember{Name: m.name, Kind: "tree", ID: m.id})
	}
	mustOK(t, captureCall(cfg, http.MethodPost, url.Values{}, req, &CaptureResult{}))
	a.release(t, 2)
	mustOK(t, captureCall(cfg, http.MethodPost, url.Values{}, CaptureRequest{Version: 1, Series: req.Series, Operation: newUUIDv7(), Experiment: &ExperimentRequest{}}, &CaptureResult{}))
	one, err := expRemoteAt(cfg, req.Series, 1)
	mustOK(t, err)
	two, err := expRemoteAt(cfg, req.Series, 2)
	mustOK(t, err)
	if local := must2(a.r.s.ExperimentAt(req.Series, 1)); !reflect.DeepEqual(one.ExperimentRecord, local.ExperimentRecord) {
		t.Fatal("the record by S3 names is not the store's")
	}
	if p := df219Part(t, two, "bin").Provenance; p == nil || p.Builder != "go build ./..." || len(two.Roles[2].From) != 2 {
		t.Fatalf("%+v %+v", p, two.Roles)
	}
	d, err := expCompareRemote(cfg, &one.ExperimentRecord, &two.ExperimentRecord)
	mustOK(t, err)
	for _, m := range d.Members {
		if m.Member == "image" && (m.Kept != 4 || m.Added != 3) || m.Member == "cache" && (m.Kept != 3 || m.Added != 2) {
			t.Fatalf("%+v", m)
		}
	}
}

// FuzzDF223Graph: a directory's index.json, manifests and cache entries, whatever they hold, are read without a panic, and a
// closure that is accepted names only blobs that are there with their digest.
func FuzzDF223Graph(f *testing.F) {
	im := df198Make(&testing.T{}, []byte("layer"))
	ix := fmt.Appendf(nil, `{"schemaVersion":2,"manifests":[{"mediaType":%q,"digest":%q,"size":%d,"annotations":{"org.opencontainers.image.ref.name":"v1"}}]}`,
		ociImageType, df198Sum(im.manifest), len(im.manifest))
	f.Add(ix, im.manifest, []byte("v1 x"))
	f.Add([]byte(`{"manifests":[{"digest":"sha256:00","size":-1}]}`), []byte("{}"), buildEntry([32]byte{1}, [32]byte{2}, 3, 4))
	f.Fuzz(func(t *testing.T, index, manifest, entry []byte) {
		dir := t.TempDir()
		put := func(name string, b []byte) {
			mustOK(t, os.MkdirAll(filepath.Dir(filepath.Join(dir, name)), 0o755))
			mustOK(t, os.WriteFile(filepath.Join(dir, name), b, 0o644))
		}
		put("index.json", index)
		put(ociPathOf(ociBlobDir, df198Sum(manifest)), manifest)
		for _, b := range append([][]byte{im.config}, im.layers...) {
			put(ociPathOf(ociBlobDir, df198Sum(b)), b)
		}
		put("ab/"+strings.Repeat("ab", 32)+"-a", entry)
		files := must2(ckHostFiles(dir))
		d, err := expDerive(files, ExperimentRole{Member: "m", Role: "image"}, nil, true)
		if err == nil {
			for l := range strings.Lines(string(d.blobs)) {
				digest, _, _ := strings.Cut(l, "\t")
				b, rerr := os.ReadFile(filepath.Join(dir, ociPathOf(ociBlobDir, digest)))
				if rerr != nil || df198Sum(b) != digest {
					t.Fatalf("closure names %s: %v", digest, rerr)
				}
			}
		}
		expDerive(files, ExperimentRole{Member: "m", Role: "gocache"}, nil, true)
	})
}
