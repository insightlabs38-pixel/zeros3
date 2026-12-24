// peers holds what the native client is compared with. All of it talks plain S3 to the same server.
//
//	peers objects ENDPOINT BUCKET DIR   a GOCACHEPROG with one object per action and one per output
//	peers save ENDPOINT BUCKET KEY DIR  the directory as tar.zst, one PUT
//	peers load ENDPOINT BUCKET KEY DIR  the reverse
package main

import (
	"archive/tar"
	"bufio"
	"bytes"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/klauspost/compress/zstd"
)

const ak, sk = "AKIAZEROS3EXAMPLE01", "zeros3exampleSecretKeyForM1TestingOnly01"

var client = &http.Client{Transport: &http.Transport{MaxIdleConnsPerHost: 64}}

func mac(k []byte, s string) []byte {
	h := hmac.New(sha256.New, k)
	h.Write([]byte(s))
	return h.Sum(nil)
}

func do(method, url string, body []byte) (int, []byte) {
	r, _ := http.NewRequest(method, url, bytes.NewReader(body))
	now := time.Now().UTC().Format("20060102T150405Z")
	sum := sha256.Sum256(body)
	hs := hex.EncodeToString(sum[:])
	r.Header.Set("X-Amz-Date", now)
	r.Header.Set("X-Amz-Content-Sha256", hs)
	canon := method + "\n" + r.URL.EscapedPath() + "\n\nhost:" + r.URL.Host + "\nx-amz-content-sha256:" + hs + "\nx-amz-date:" + now + "\n\nhost;x-amz-content-sha256;x-amz-date\n" + hs
	c := sha256.Sum256([]byte(canon))
	scope := now[:8] + "/us-east-1/s3/aws4_request"
	k := mac(mac(mac(mac([]byte("AWS4"+sk), now[:8]), "us-east-1"), "s3"), "aws4_request")
	sig := hex.EncodeToString(mac(k, "AWS4-HMAC-SHA256\n"+now+"\n"+scope+"\n"+hex.EncodeToString(c[:])))
	r.Header.Set("Authorization", "AWS4-HMAC-SHA256 Credential="+ak+"/"+scope+", SignedHeaders=host;x-amz-content-sha256;x-amz-date, Signature="+sig)
	resp, err := client.Do(r)
	if err != nil {
		return 0, nil
	}
	defer resp.Body.Close()
	b, err := io.ReadAll(resp.Body)
	if err != nil {
		return 0, nil
	}
	return resp.StatusCode, b
}

type req struct {
	ID                 int64
	Command            string
	ActionID, OutputID []byte
	BodySize           int64
}

type resp struct {
	ID            int64
	Err           string   `json:",omitempty"`
	KnownCommands []string `json:",omitempty"`
	Miss          bool     `json:",omitempty"`
	OutputID      []byte   `json:",omitempty"`
	Size          int64    `json:",omitempty"`
	DiskPath      string   `json:",omitempty"`
}

func objects(base, dir string) {
	os.MkdirAll(dir, 0o755)
	var mu sync.Mutex
	enc := json.NewEncoder(os.Stdout)
	say := func(r resp) { mu.Lock(); enc.Encode(r); mu.Unlock() }
	say(resp{KnownCommands: []string{"get", "put", "close"}})
	in := bufio.NewReaderSize(os.Stdin, 1<<20)
	d := json.NewDecoder(in)
	var wg, up sync.WaitGroup
	slots := make(chan struct{}, 32)
	for {
		var q req
		if d.Decode(&q) != nil {
			return
		}
		switch q.Command {
		case "get":
			wg.Go(func() {
				code, b := do("GET", base+"/a/"+hex.EncodeToString(q.ActionID), nil)
				if code != 200 || len(b) != 32 {
					say(resp{ID: q.ID, Miss: true})
					return
				}
				p := filepath.Join(dir, hex.EncodeToString(b))
				fi, err := os.Stat(p)
				if err != nil {
					code, data := do("GET", base+"/d/"+hex.EncodeToString(b), nil)
					if s := sha256.Sum256(data); code != 200 || !bytes.Equal(s[:], b) {
						say(resp{ID: q.ID, Miss: true})
						return
					}
					f, _ := os.CreateTemp(dir, "t")
					f.Write(data)
					f.Close()
					os.Rename(f.Name(), p)
					fi, _ = os.Stat(p)
				}
				say(resp{ID: q.ID, OutputID: b, Size: fi.Size(), DiskPath: p})
			})
		case "put":
			var s string
			if q.BodySize > 0 {
				d.Decode(&s)
			}
			wg.Go(func() {
				data, _ := base64.StdEncoding.DecodeString(s)
				p := filepath.Join(dir, hex.EncodeToString(q.OutputID))
				os.WriteFile(p, data, 0o644)
				say(resp{ID: q.ID, DiskPath: p})
				up.Go(func() {
					slots <- struct{}{}
					do("PUT", base+"/d/"+hex.EncodeToString(q.OutputID), data)
					do("PUT", base+"/a/"+hex.EncodeToString(q.ActionID), q.OutputID)
					<-slots
				})
			})
		case "close":
			wg.Wait()
			up.Wait()
			say(resp{ID: q.ID})
			return
		}
	}
}

func must(err error) {
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func main() {
	a := os.Args
	base := strings.TrimRight(a[2], "/") + "/" + a[3]
	switch a[1] {
	case "objects":
		objects(base, a[4])
	case "save":
		var b bytes.Buffer
		z, _ := zstd.NewWriter(&b)
		t := tar.NewWriter(z)
		must(filepath.Walk(a[5], func(p string, fi os.FileInfo, err error) error {
			if err != nil || !fi.Mode().IsRegular() {
				return err
			}
			rel, _ := filepath.Rel(a[5], p)
			data, err := os.ReadFile(p)
			t.WriteHeader(&tar.Header{Name: rel, Mode: 0o644, Size: int64(len(data)), ModTime: fi.ModTime()})
			t.Write(data)
			return err
		}))
		t.Close()
		z.Close()
		if code, m := do("PUT", base+"/"+a[4], b.Bytes()); code != 200 {
			must(fmt.Errorf("%d %s", code, m))
		}
	case "load":
		code, b := do("GET", base+"/"+a[4], nil)
		if code != 200 {
			must(fmt.Errorf("%d", code))
		}
		z, _ := zstd.NewReader(bytes.NewReader(b))
		t := tar.NewReader(z)
		for {
			h, err := t.Next()
			if err == io.EOF {
				return
			}
			must(err)
			p := filepath.Join(a[5], h.Name)
			os.MkdirAll(filepath.Dir(p), 0o755)
			f, err := os.Create(p)
			must(err)
			io.Copy(f, t)
			f.Close()
			os.Chtimes(p, h.ModTime, h.ModTime)
		}
	}
}
