package main

import (
	"bytes"
	"fmt"
	"io"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestCLIByteBudgetHelper5144(t *testing.T) {
	if os.Getenv("ZS_CLI_HELPER5144") != "1" {
		return
	}
	i := slices.Index(os.Args, "--")
	if i < 0 || i+1 >= len(os.Args) {
		os.Exit(3)
	}
	args := os.Args[i+2:]
	switch os.Args[i+1] {
	case "compact":
		runCompact(args)
	case "repack":
		runRepack(args)
	case "rebalance":
		runTierRebalance(args)
	case "authority":
		runAuthority(args)
	default:
		os.Exit(3)
	}
	os.Exit(0)
}
func TestCLIByteBudgetRepresentation5144(t *testing.T) {
	for _, n := range []int64{1, 64, math.MaxInt64 >> 20} {
		b, e := packTargetMiB(n)
		if e != nil || b != n*(1<<20) || b <= 0 {
			t.Fatal(n, b, e)
		}
	}
	for _, n := range []int64{-1, 0, (math.MaxInt64 >> 20) + 1, (1 << 44) + 64, math.MaxInt64} {
		if _, e := packTargetMiB(n); e == nil {
			t.Fatal("invalid size admitted", n)
		}
	}
	invoke := func(args ...string) ([]byte, error) {
		cmd := exec.Command(os.Args[0], append([]string{"-test.run=^TestCLIByteBudgetHelper5144$", "--"}, args...)...)
		cmd.Env = append(os.Environ(), "ZS_CLI_HELPER5144=1")
		return cmd.CombinedOutput()
	}
	absent := filepath.Join(t.TempDir(), "must-not-open")
	for _, cmd := range []string{"compact", "repack", "rebalance"} {
		for _, n := range []int64{0, -1, (math.MaxInt64 >> 20) + 1, (1 << 44) + 64, math.MaxInt64} {
			b, e := invoke(cmd, "-store", absent, "-pack-size-mib", fmt.Sprint(n))
			if e == nil || !bytes.Contains(b, []byte("pack-size-mib must be positive and representable")) {
				t.Fatal(cmd, n, string(b), e)
			}
			if _, e = os.Stat(absent); !os.IsNotExist(e) {
				t.Fatal("invalid target opened store", cmd, n, e)
			}
		}
	}
	for _, c := range []struct{ sub, flag, value, reason string }{
		{"optimize", "-work-budget-mib", "-1", "work-budget-mib must be nonnegative"},
		{"optimize", "-work-budget-mib", fmt.Sprint(int64(1) << 44), "work-budget-mib must be nonnegative"},
		{"optimize", "-work-budget-mib", fmt.Sprint(int64(math.MaxInt64)), "work-budget-mib must be nonnegative"},
		{"rebase", "-reserve-free-mib", fmt.Sprint(uint64(1) << 44), "reserve-free-mib is too large"},
		{"migrate", "-reserve-free-mib", fmt.Sprint(uint64(1) << 44), "reserve-free-mib is too large"},
		{"optimize", "-reserve-free-mib", fmt.Sprint(uint64(1) << 44), "reserve-free-mib is too large"},
	} {
		b, e := invoke("authority", c.sub, "-store", absent, c.flag, c.value)
		if e == nil || !strings.Contains(string(b), c.reason) {
			t.Fatal(c, string(b), e)
		}
		if _, e = os.Stat(absent); !os.IsNotExist(e) {
			t.Fatal("invalid authority budget opened store", c, e)
		}
	}
	// Actual native store, ordinary valid target command behavior and exact body.
	root := t.TempDir()
	s, e := OpenStore(root)
	if e != nil {
		t.Fatal(e)
	}
	if e = s.CreateBucket("source-fixture"); e != nil {
		t.Fatal(e)
	}
	f, e := os.Open(filepath.Join(os.Getenv("ZS_ROOT5144"), "owner247/zeros3.go"))
	if e != nil {
		t.Fatal(e)
	}
	body := make([]byte, 32<<10)
	_, e = io.ReadFull(f, body)
	f.Close()
	if e != nil {
		t.Fatal(e)
	}
	if _, e = s.PutObject("source-fixture", "source.go", body, "text/plain", nil); e != nil {
		t.Fatal(e)
	}
	if e = s.Close(); e != nil {
		t.Fatal(e)
	}
	for _, cmd := range []string{"compact", "repack", "rebalance"} {
		args := []string{cmd, "-store", root, "-pack-size-mib", "1", "-json"}
		if cmd == "compact" {
			args = append(args, "-dry-run")
		}
		out, e := invoke(args...)
		if e != nil {
			t.Fatal("ordinary valid command", cmd, string(out), e)
		}
		t.Logf("ordinary valid %s exit0", cmd)
	}
	s, e = OpenStore(root)
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	_, out, e := s.GetObject("source-fixture", "source.go")
	if e != nil || !bytes.Equal(out, body) {
		t.Fatal("ordinary body changed", e)
	}
	v, e := s.Verify(true)
	if e != nil || !v.OK() {
		t.Fatal(v, e)
	}
	t.Log("actual CLI invalid signed/unsigned wrap inputs refused before store open; three ordinary valid pack commands exact")
}
