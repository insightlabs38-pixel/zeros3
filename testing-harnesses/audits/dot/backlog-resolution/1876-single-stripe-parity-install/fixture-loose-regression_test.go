package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"
)

func TestBacklogNativeSingleStripeInstall1876(t *testing.T) {
	ok := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	src, e := os.ReadFile("/tmp/zs-base211/zeros3.go")
	ok(e)
	wchar := func() uint64 {
		b, e := os.ReadFile("/proc/self/io")
		if e != nil {
			t.Fatal(e)
		}
		for _, l := range strings.Split(string(b), "\n") {
			if k, v, yes := strings.Cut(l, ":"); yes && k == "wchar" {
				n, e := strconv.ParseUint(strings.TrimSpace(v), 10, 64)
				ok(e)
				return n
			}
		}
		t.Fatal("no wchar")
		return 0
	}
	for _, c := range []struct {
		name               string
		n                  int
		compressed, single bool
	}{{"raw4M", 4 << 20, false, true}, {"compressed7M", 7 << 20, true, true}, {"raw9M", 9 << 20, false, false}} {
		t.Run(c.name, func(t *testing.T) {
			ok := func(e error) {
				t.Helper()
				if e != nil {
					t.Fatal(e)
				}
			}
			root := t.TempDir()
			s, e := OpenStore(root)
			ok(e)
			ok(s.CreateBucket("parity"))
			body := src[:c.n]
			o, e := s.PutObject("parity", "body", body, "application/octet-stream", nil)
			ok(e)
			man, e := s.readVerifiedManifest(o.manifestUUID, o.manifestSHA256)
			ok(e)
			b, e := s.newPackBuilder(tierHot, newCompressor(c.compressed), len(man.Chunks))
			ok(e)
			defer b.Abort()
			off := int64(0)
			seen := map[[32]byte]string{}
			for _, ch := range man.Chunks {
				sum, e := decodeHexSHA256(ch.SHA256)
				ok(e)
				p := body[off : off+ch.Length]
				off += ch.Length
				if sha256.Sum256(p) != sum {
					t.Fatal("manifest geometry")
				}
				if _, hit := seen[sum]; !hit {
					b.Add(sum, p)
					seen[sum] = s.chunkPath(sum)
				}
			}
			if off != int64(len(body)) {
				t.Fatal("manifest length")
			}
			staged, _, e := b.Finish()
			ok(e)
			_, _, e = verifyPackFile(staged)
			ok(e)
			id := b.sum
			parent := tierPackDir(root, tierHot)
			ok(os.MkdirAll(parent, 0700))
			pack := filepath.Join(parent, fmt.Sprintf("%x", id)+packFileSuffix)
			ok(os.Rename(staged, pack))
			ok(s.Close())
			for _, p := range seen {
				// Native PutObject/Close may already have packed these chunks.
				// An absent loose path is the desired condition, not a test failure.
				if err := os.Remove(p); err != nil && !os.IsNotExist(err) {
					t.Fatal(err)
				}
				if _, err := os.Lstat(p); !os.IsNotExist(err) {
					t.Fatalf("loose copy remains: %s %v", p, err)
				}
			}
			original, e := os.ReadFile(pack)
			ok(e)
			if (len(original) <= packParityStripe) != c.single {
				t.Fatal("stripe fixture", len(original))
			}
			side := filepath.Join(t.TempDir(), "parity")
			_, e = makePackParity(pack, side)
			ok(e)
			sideOriginal, e := os.ReadFile(side)
			ok(e)
			check := func() {
				got, e := os.ReadFile(pack)
				ok(e)
				if !bytes.Equal(got, original) {
					t.Fatal("physical pack mismatch")
				}
			}
			install := func(stock bool) (packParityReport, error) {
				if stock {
					return stockInstallPackParity1876(root, tierHot, id, side)
				}
				return installPackParity(root, tierHot, id, side)
			}
			for pair := range 3 {
				for arm := range 2 {
					stock := (pair+arm)%2 == 0
					a := wchar()
					start := time.Now()
					r, e := install(stock)
					elapsed := time.Since(start)
					writes := wchar() - a
					ok(e)
					if r.RestoredBlocks != 0 || r.BackupPath != "" || r.PackSHA256 != fmt.Sprintf("%x", sha256.Sum256(original)) || r.PackID != fmt.Sprintf("%x", id) {
						t.Fatal("healthy report", r)
					}
					check()
					t.Logf("case=%s healthy stock=%t pair=%d physicalBytes=%d wall=%v wchar=%d", c.name, stock, pair, len(original), elapsed, writes)
				}
			}
			// First and late local scratch block damage; preserve original damaged
			// backup, exact authenticated replacement and identical prior report.
			for _, at := range []int{123, len(original) - 17} {
				for _, stock := range []bool{true, false} {
					corrupt := bytes.Clone(original)
					corrupt[at] ^= 0x40
					ok(os.WriteFile(pack, corrupt, 0600))
					a := wchar()
					start := time.Now()
					r, e := install(stock)
					elapsed := time.Since(start)
					writes := wchar() - a
					ok(e)
					if r.RestoredBlocks != 1 || r.BackupPath == "" || r.PackSHA256 != fmt.Sprintf("%x", sha256.Sum256(original)) {
						t.Fatal("repair report", r)
					}
					backup, e := os.ReadFile(r.BackupPath)
					ok(e)
					if !bytes.Equal(backup, corrupt) {
						t.Fatal("backup differs")
					}
					check()
					t.Logf("case=%s damagedOffset=%d stock=%t wall=%v wchar=%d exact=%s", c.name, at, stock, elapsed, writes, r.PackSHA256)
				}
			}
			// Same-stripe two damaged members and damaged parity seal, owned test
			// fixture only. Both must refuse without replacing the damaged pack.
			bad := bytes.Clone(original)
			if len(bad) > packParityBlock+10 {
				bad[3] ^= 1
				bad[packParityBlock+10] ^= 1
				for _, stock := range []bool{true, false} {
					ok(os.WriteFile(pack, bad, 0600))
					if _, e := install(stock); e == nil {
						t.Fatal("two-member loss accepted")
					}
					got, e := os.ReadFile(pack)
					ok(e)
					if !bytes.Equal(got, bad) {
						t.Fatal("refusal changed original")
					}
				}
			}
			ok(os.WriteFile(pack, original, 0600))
			badSide := bytes.Clone(sideOriginal)
			badSide[len(badSide)-1] ^= 1
			ok(os.WriteFile(side, badSide, 0600))
			for _, stock := range []bool{true, false} {
				if _, e := install(stock); e == nil {
					t.Fatal("bad sidecar accepted")
				}
				check()
			}
			ok(os.WriteFile(side, sideOriginal, 0600))
			reopened, e := OpenStore(root)
			ok(e)
			defer reopened.Close()
			got, e := reopened.manifestBytes(man)
			ok(e)
			if !bytes.Equal(got, body) {
				t.Fatal("pack-only original object")
			}
			v, e := reopened.Verify(true)
			ok(e)
			if !v.OK() {
				t.Fatal(v.Issues)
			}
		})
	}
}
