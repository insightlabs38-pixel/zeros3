package main

import (
	"bufio"
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"fmt"
	"math/big"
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

func TestBacklogServe296Child(t *testing.T) {
	if os.Getenv("ZEROS3_BACKLOG_296_CHILD") != "1" {
		return
	}
	args := []string{"-store", os.Getenv("ZS296_STORE"), "-addr", os.Getenv("ZS296_ADDR"), "-access-key", "local296fixture", "-secret-key", "local296fixtureSecret", "-region", "us-east-1"}
	if c := os.Getenv("ZS296_CERT"); c != "" {
		args = append(args, "-tls-cert", c, "-tls-key", os.Getenv("ZS296_KEY"))
	}
	runServe(args)
}
func serve296Command(ctx context.Context, store, addr, cert, key string) *exec.Cmd {
	cmd := exec.CommandContext(ctx, os.Args[0], "-test.run", "^TestBacklogServe296Child$")
	cmd.Env = append(os.Environ(), "ZEROS3_BACKLOG_296_CHILD=1", "ZS296_STORE="+store, "ZS296_ADDR="+addr, "ZS296_CERT="+cert, "ZS296_KEY="+key)
	return cmd
}
func TestBacklogServe296Busy(t *testing.T) {
	listener, e := net.Listen("tcp", "127.0.0.1:0")
	if e != nil {
		t.Fatal(e)
	}
	defer listener.Close()
	root := filepath.Join(t.TempDir(), "not-created")
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	at := time.Now()
	out, e := serve296Command(ctx, root, listener.Addr().String(), "", "").CombinedOutput()
	wall := time.Since(at)
	if e == nil || !strings.Contains(string(out), "serve failed") || !strings.Contains(string(out), "bind") {
		t.Fatalf("expected genuine occupied-port failure %v %s", e, out)
	}
	_, e = os.Stat(root)
	created := e == nil
	if e != nil && !os.IsNotExist(e) {
		t.Fatal(e)
	}
	if os.Getenv("ZEROS3_BACKLOG_296_EXPECT_EARLY") == "1" && created {
		t.Fatal("busy port modified unopened store")
	}
	t.Logf("occupied bind failure wall=%s created_store=%t", wall, created)
}
func serve296Certificate(t *testing.T) (string, string, *x509.CertPool) {
	t.Helper()
	key, e := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if e != nil {
		t.Fatal(e)
	}
	now := time.Now()
	cert := &x509.Certificate{SerialNumber: big.NewInt(1), Subject: pkix.Name{CommonName: "local fixture"}, NotBefore: now.Add(-time.Hour), NotAfter: now.Add(time.Hour), IPAddresses: []net.IP{net.ParseIP("127.0.0.1")}, KeyUsage: x509.KeyUsageDigitalSignature | x509.KeyUsageCertSign, ExtKeyUsage: []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth}, IsCA: true, BasicConstraintsValid: true}
	der, e := x509.CreateCertificate(rand.Reader, cert, cert, &key.PublicKey, key)
	if e != nil {
		t.Fatal(e)
	}
	kb, e := x509.MarshalECPrivateKey(key)
	if e != nil {
		t.Fatal(e)
	}
	cp := pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der})
	kp := pem.EncodeToMemory(&pem.Block{Type: "EC PRIVATE KEY", Bytes: kb})
	dir := t.TempDir()
	cf, kf := filepath.Join(dir, "cert.pem"), filepath.Join(dir, "key.pem")
	if e = os.WriteFile(cf, cp, 0600); e != nil {
		t.Fatal(e)
	}
	if e = os.WriteFile(kf, kp, 0600); e != nil {
		t.Fatal(e)
	}
	roots := x509.NewCertPool()
	if !roots.AppendCertsFromPEM(cp) {
		t.Fatal("local root")
	}
	return cf, kf, roots
}
func TestBacklogServe296Success(t *testing.T) {
	for _, secure := range []bool{false, true} {
		t.Run(fmt.Sprint(secure), func(t *testing.T) {
			ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
			defer cancel()
			var cert, key string
			scheme := "http"
			tr := &http.Transport{}
			if secure {
				var roots *x509.CertPool
				cert, key, roots = serve296Certificate(t)
				tr.TLSClientConfig = &tls.Config{RootCAs: roots, MinVersion: tls.VersionTLS12}
				scheme = "https"
			}
			defer tr.CloseIdleConnections()
			cmd := serve296Command(ctx, t.TempDir(), "127.0.0.1:0", cert, key)
			errpipe, e := cmd.StderrPipe()
			if e != nil {
				t.Fatal(e)
			}
			if e = cmd.Start(); e != nil {
				t.Fatal(e)
			}
			finished := make(chan error, 1)
			listen := make(chan string, 1)
			go func() {
				start := bufio.NewScanner(errpipe)
				for start.Scan() {
					line := start.Text()
					at := strings.Index(line, "listening on ")
					if at >= 0 {
						fields := strings.Fields(line[at:])
						if len(fields) >= 3 {
							select {
							case listen <- fields[2]:
							default:
							}
						}
					}
				}
				finished <- cmd.Wait()
			}()
			exited := false
			defer func() {
				if !exited {
					cmd.Process.Kill()
					<-finished
				}
			}()
			var addr string
			select {
			case addr = <-listen:
			case e = <-finished:
				exited = true
				t.Fatal("child before listen", e)
			case <-ctx.Done():
				t.Fatal(ctx.Err())
			}
			client := &http.Client{Transport: tr, Timeout: 3 * time.Second}
			resp, e := client.Get(scheme + "://" + addr + "/")
			if e != nil {
				t.Fatal("normal bound listener", e)
			}
			resp.Body.Close()
			if resp.StatusCode < 400 || resp.StatusCode >= 500 {
				t.Fatal("expected ordinary unsigned request rejection", resp.StatusCode)
			}
			if e = cmd.Process.Signal(syscall.SIGTERM); e != nil {
				t.Fatal(e)
			}
			select {
			case e = <-finished:
				exited = true
				if e != nil {
					t.Fatal("graceful shutdown", e)
				}
			case <-ctx.Done():
				t.Fatal(ctx.Err())
			}
			l, e := net.Listen("tcp", addr)
			if e != nil {
				t.Fatal("listener not released", e)
			}
			l.Close()
			t.Logf("TLS=%t actual loopback listener ready and released, status=%d", secure, resp.StatusCode)
		})
	}
}
