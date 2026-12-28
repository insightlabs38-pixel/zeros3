package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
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
		if rel == "FORMAT.json" {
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
func TestBacklogManifestUpgradeReference2703(t *testing.T) {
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
			// Private reference to the explicit offline configuration change. No
			// root/manifest/journal data is rewritten. Fence before allowing any
			// compact write, and take both existing ownership locks.
			lock, e := acquireStoreLock(root, true)
			must(e)
			writer, e := flockStore(root, writerLockDir, syscall.LOCK_EX, false)
			must(e)
			f.ManifestBinary = manifestCompactMarker
			f.Features = append(append([]string(nil), f.Features...), manifestCompactFeature)
			data, e := json.MarshalIndent(f, "", "  ")
			must(e)
			must(writeFormatFile(root, data))
			must(syncDir(root))
			writer.release()
			lock.release()
			after, e := sourceNames2703(root)
			must(e)
			if !maps.Equal(before, after) {
				t.Fatal("marker-only upgrade changed non-format source")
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
