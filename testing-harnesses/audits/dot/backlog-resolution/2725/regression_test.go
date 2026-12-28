package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"maps"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"
)

func sourceNames2703(root string) (map[string][32]byte, error) {
	out := map[string][32]byte{}
	e := filepath.WalkDir(root, func(p string, d fs.DirEntry, e error) error {
		if e != nil {
			return e
		}
		if d.IsDir() {
			return nil
		}
		rel, e := filepath.Rel(root, p)
		if e != nil {
			return e
		}
		if rel == "FORMAT.json" || rel == filepath.Join(protLocalDir, protFormatTwin) {
			return nil
		}
		b, e := os.ReadFile(p)
		if e != nil {
			return e
		}
		out[rel] = sha256.Sum256(b)
		return nil
	})
	return out, e
}
func TestBacklogNativeManifestUpgrade2711(t *testing.T) {
	if root := os.Getenv("ZS_MANIFEST_FORMAT_CLI_2711"); root != "" {
		if os.Getenv("ZS_MANIFEST_FORMAT_CUT_2711") == "1" {
			testHook = func(p string) {
				if p == hookFormatTwin {
					os.Exit(73)
				}
			}
		}
		os.Args = []string{"zeros3", "manifest-format", "-store", root}
		if os.Getenv("ZS_MANIFEST_FORMAT_APPLY_2711") == "1" {
			os.Args = append(os.Args, "-apply")
		}
		main()
		return
	}
	oldBin := "/workspace/scratch/59970b1bf780/zs-old-df70-2703"
	if _, e := os.Stat(oldBin); e != nil {
		t.Fatal("exact old compiled predecessor unavailable", e)
	}
	src, e := os.ReadFile("/tmp/zs-base235/zeros3.go")
	if e != nil {
		t.Fatal(e)
	}
	for _, mode := range []string{"off", "legacy-on"} {
		t.Run(mode, func(t *testing.T) {
			must := func(e error) {
				t.Helper()
				if e != nil {
					t.Fatal(e)
				}
			}
			root := t.TempDir()
			l, e := net.Listen("tcp", "127.0.0.1:0")
			must(e)
			addr := l.Addr().String()
			must(l.Close())
			cred := Credentials{AccessKeyID: "LOCAL2703", SecretAccessKey: "OwnedManifestMigrationFixture"}
			cmd := exec.Command(oldBin, "serve", "-store", root, "-addr", addr, "-access-key", cred.AccessKeyID, "-secret-key", cred.SecretAccessKey, "-region", "us-east-1", "-maintenance", "off")
			cmd.Env = append(os.Environ(), "ZEROS3_MANIFEST_BINARY="+mode)
			var logs bytes.Buffer
			cmd.Stdout, cmd.Stderr = &logs, &logs
			must(cmd.Start())
			waiting := make(chan error, 1)
			go func() { waiting <- cmd.Wait() }()
			stopped := false
			defer func() {
				if !stopped {
					_ = cmd.Process.Kill()
					<-waiting
				}
			}()
			client := &http.Client{Timeout: time.Second}
			cfg := syncClientConfig{Endpoint: "http://" + addr, Creds: cred, Region: "us-east-1", HTTPClient: client, Out: io.Discard}
			deadline := time.Now().Add(20 * time.Second)
			for {
				r, _, e := cfg.signAndDo(t.Context(), http.MethodGet, "/", nil, nil)
				if e == nil && r.StatusCode == 200 {
					break
				}
				if time.Now().After(deadline) {
					t.Fatal("exact old binary did not start", e)
				}
				select {
				case x := <-waiting:
					stopped = true
					t.Fatal("old exited", x)
				default:
				}
				time.Sleep(20 * time.Millisecond)
			}
			r, _, e := cfg.signAndDo(t.Context(), http.MethodPut, "/fixture", nil, nil)
			must(e)
			if r.StatusCode != 200 {
				t.Fatal("old bucket", r.StatusCode)
			}
			const n = 32
			const size = 4096
			for i := 0; i < n; i++ {
				r, _, e = cfg.signAndDo(t.Context(), http.MethodPut, syncObjectPath("fixture", fmt.Sprintf("old/%03d", i)), src[i*size:(i+1)*size], nil)
				must(e)
				if r.StatusCode != 200 {
					t.Fatal("old native put", i, r.StatusCode)
				}
			}
			if _, e := manifestFormatUpgrade(root, true); e == nil {
				t.Fatal("actual old active writer not refused")
			}
			must(cmd.Process.Signal(syscall.SIGTERM))
			select {
			case e = <-waiting:
				stopped = true
				must(e)
			case <-time.After(30 * time.Second):
				t.Fatal("old server shutdown")
			}
			oldVerify := func() ([]byte, error) {
				return exec.Command(oldBin, "verify", "-store", root, "-deep", "-json").CombinedOutput()
			}
			out, e := oldVerify()
			if e != nil {
				t.Fatal("actual predecessor pre-upgrade exact verification", e, string(out))
			}
			must(protectInit(root, protInitOptions{K: 4, M: 1}))
			twinPath := filepath.Join(root, protLocalDir, protFormatTwin)
			correctTwin, e := os.ReadFile(twinPath)
			must(e)
			other := t.TempDir()
			otherStore, e := OpenStore(other)
			must(e)
			must(otherStore.Close())
			must(protectInit(other, protInitOptions{K: 4, M: 1}))
			wrongTwin, e := os.ReadFile(filepath.Join(other, protLocalDir, protFormatTwin))
			must(e)
			must(os.WriteFile(twinPath, wrongTwin, 0644))
			primaryBefore, e := os.ReadFile(filepath.Join(root, "FORMAT.json"))
			must(e)
			for _, apply := range []bool{false, true} {
				if _, e = manifestFormatUpgrade(root, apply); e == nil || !strings.Contains(e.Error(), "different stores") {
					t.Fatal("verified foreign twin must refuse", apply, e)
				}
			}
			primaryAfter, e := os.ReadFile(filepath.Join(root, "FORMAT.json"))
			must(e)
			wrongAfter, e := os.ReadFile(twinPath)
			must(e)
			if !bytes.Equal(primaryBefore, primaryAfter) || !bytes.Equal(wrongTwin, wrongAfter) {
				t.Fatal("foreign refusal changed files")
			}
			must(os.WriteFile(twinPath, correctTwin, 0644))
			ro, e := OpenStoreShared(root)
			must(e)
			type manifest struct {
				id  string
				sha [32]byte
				raw []byte
			}
			receipts := make([]manifest, n)
			var oldBytes, newBytes int
			for i := 0; i < n; i++ {
				k := fmt.Sprintf("old/%03d", i)
				o, e := ro.objFind("fixture", k)
				must(e)
				if o == nil {
					t.Fatal("old object missing")
				}
				data, _, e := ro.loadManifestBytesV(o.manifestUUID, o.manifestSHA256, nil)
				must(e)
				if mode == "off" && isBinaryManifest(data) || mode != "off" && (!isBinaryManifest(data) || bytes.HasPrefix(data, []byte(manifestCompactMagic))) {
					t.Fatal("actual old format", mode)
				}
				receipts[i] = manifest{o.manifestUUID, o.manifestSHA256, bytes.Clone(data)}
				oldBytes += len(data)
				_, got, e := ro.GetObject("fixture", k)
				must(e)
				if !bytes.Equal(got, src[i*size:(i+1)*size]) {
					t.Fatal("old native body")
				}
			}
			must(ro.Close())
			before, e := sourceNames2703(root)
			must(e)
			f, e := readStoreFormat(root)
			must(e)
			if f.ManifestBinary == manifestCompactMarker {
				t.Fatal("unexpected old compact")
			}

			formatPath := filepath.Join(root, "FORMAT.json")
			formatBefore, e := os.ReadFile(formatPath)
			must(e)
			exe, e := os.Executable()
			must(e)
			cli := func(apply, cut bool) ([]byte, error) {
				c := exec.Command(exe, "-test.run", "^TestBacklogNativeManifestUpgrade2711$")
				c.Env = append(os.Environ(), "ZS_MANIFEST_FORMAT_CLI_2711="+root)
				if apply {
					c.Env = append(c.Env, "ZS_MANIFEST_FORMAT_APPLY_2711=1")
				}
				if cut {
					c.Env = append(c.Env, "ZS_MANIFEST_FORMAT_CUT_2711=1")
				}
				return c.CombinedOutput()
			}
			decode := func(raw []byte) ManifestFormatReport {
				var p ManifestFormatReport
				must(json.NewDecoder(bytes.NewReader(raw)).Decode(&p))
				return p
			}
			raw, e := cli(false, false)
			must(e)
			dry := decode(raw)
			if !dry.WouldChange || dry.Applied || dry.Changed || dry.Fence != manifestCompactFeature {
				t.Fatal("actual dry run", dry)
			}
			sameFormat, e := os.ReadFile(formatPath)
			must(e)
			if !bytes.Equal(formatBefore, sameFormat) {
				t.Fatal("dry changed format")
			}
			raw, e = cli(true, true)
			var ex *exec.ExitError
			if !errors.As(e, &ex) || ex.ExitCode() != 73 {
				t.Fatal("actual prepublication format cut", e, string(raw))
			}
			sameFormat, e = os.ReadFile(formatPath)
			must(e)
			if !bytes.Equal(formatBefore, sameFormat) {
				t.Fatal("prepublication cut changed format")
			}
			stagedTwin := readFormatTwin(root)
			var staged storeFormat
			if stagedTwin == nil || json.Unmarshal(stagedTwin, &staged) != nil || staged.StoreID != f.StoreID || staged.ManifestBinary != manifestCompactMarker || !formatAgrees(sameFormat, stagedTwin) {
				t.Fatal("actual protected twin cut boundary")
			}

			raw, e = cli(true, false)
			must(e)
			changed := decode(raw)
			if !changed.Applied || !changed.Changed || !changed.ExistingRecordsUnchanged {
				t.Fatal("actual apply", changed)
			}
			newFormat, e := os.ReadFile(formatPath)
			must(e)
			if twin := readFormatTwin(root); !bytes.Equal(twin, newFormat) {
				t.Fatal("published primary and protected twin differ")
			}
			raw, e = cli(true, false)
			must(e)
			again := decode(raw)
			if !again.Applied || again.Changed || again.WouldChange {
				t.Fatal("actual idempotent apply", again)
			}
			sameFormat, e = os.ReadFile(formatPath)
			must(e)
			if !bytes.Equal(newFormat, sameFormat) {
				t.Fatal("idempotent apply changed format")
			}
			after, e := sourceNames2703(root)
			must(e)
			if !maps.Equal(before, after) {
				t.Fatal("marker-only protected upgrade changed other source")
			}
			oldOut, e := oldVerify()
			if e == nil || !strings.Contains(strings.ToLower(string(oldOut)), manifestCompactFeature) {
				t.Fatal("actual predecessor did not refuse exact compatibility fence", e, string(oldOut))
			}
			s, e := OpenStore(root)
			must(e)
			if !s.writeCompactManifests || !s.writeBinaryManifests {
				t.Fatal("native compact writer not selected")
			}
			for i := 0; i < n; i++ {
				k := fmt.Sprintf("new/%03d", i)
				want := src[(i+n)*size : (i+n+1)*size]
				o, e := s.PutObject("fixture", k, want, "", nil)
				must(e)
				data, _, e := s.loadManifestBytesV(o.manifestUUID, o.manifestSHA256, nil)
				must(e)
				if !bytes.HasPrefix(data, []byte(manifestCompactMagic)) {
					t.Fatal("new actual native compact record")
				}
				newBytes += len(data)
			}
			must(s.Close())
			s, e = OpenStore(root)
			must(e)
			for i, r := range receipts {
				data, _, e := s.loadManifestBytesV(r.id, r.sha, nil)
				must(e)
				if !bytes.Equal(data, r.raw) {
					t.Fatal("old manifest rewritten", i)
				}
				for _, cohort := range []string{"old", "new"} {
					_, got, e := s.GetObject("fixture", fmt.Sprintf("%s/%03d", cohort, i))
					must(e)
					j := i
					if cohort == "new" {
						j += n
					}
					if !bytes.Equal(got, src[j*size:(j+1)*size]) {
						t.Fatal("full mixed current", cohort, i)
					}
				}
			}
			v, e := s.Verify(true)
			must(e)
			if !v.OK() {
				t.Fatal(v.Issues)
			}
			must(s.Close())
			t.Logf("actual DF70 %s old %d manifests raw=%d newly compact %d raw=%d old exact bytes unchanged, marker-only nonformat files=%d, predecessor refused before new writes, mixed owner/deep exact", mode, n, oldBytes, n, newBytes, len(before))
		})
	}
}
