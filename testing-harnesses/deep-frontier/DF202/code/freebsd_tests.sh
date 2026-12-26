#!/usr/bin/env bash
# freebsd_tests.sh OUT: the root tests as a FreeBSD test binary, from a disposable copy of the tree.
# Tests of Linux-only features (mounts, extended attributes, /proc) compile against stubs that say ENOSYS; they are not
# selected in the guest. The engine is copied unchanged.
set -euo pipefail
top=$(git rev-parse --show-toplevel); out=$(realpath -m "$1"); w=$(mktemp -d); trap 'rm -rf "$w"' EXIT
cd "$top"; cp go.mod zeros3.go *_test.go "$w"; cp -r testdata "$w"; mkdir "$w/testing-harnesses"; cd "$w"
for n in 37 31; do mv "zeros3_df${n}_linux_test.go" "zeros3_df${n}_lx_test.go"; done
sed -i '/^\/\/go:build linux/d' *_lx_test.go
sed -i -E 's/st\.Mode & 0o7777/uint32(\0)/; s/[a-z]+\.Sys\(\)\.\(\*syscall\.Stat_t\)\.Mode ?& ?0o7777/uint32(\0)/' zeros3_df150_test.go
sed -i 's/Rlimit{Cur: n, Max: n}/Rlimit{Cur: int64(n), Max: int64(n)}/' zeros3_df40_test.go
rm -f zeros3_df63_test.go # its fixture is in the Linux files
sed -i -E 's/syscall\.(Setxattr|Getxattr|Listxattr|Removexattr|Fallocate|ENODATA|SYS_FADVISE64|SYS_FALLOCATE|SYS_PPOLL|MNT_DETACH|CLONE_NEWNS|CLONE_NEWUSER)\b/lx\1/g' *_test.go
sed -i '/cmd.SysProcAttr = &syscall.SysProcAttr{Unshareflags/,/^\t}$/d' zeros3_df161_test.go # it starts nothing here
cat > zeros3_hostshim_test.go <<'G'
package main

import (
	"os"
	"strconv"
	"syscall"
)

func df19EnvInt(key string, def int) int {
	if n, err := strconv.Atoi(os.Getenv(key)); err == nil {
		return n
	}
	return def
}

const (
	lxENODATA                                                                          = syscall.ENOATTR
	lxSYS_FADVISE64, lxSYS_FALLOCATE, lxSYS_PPOLL, lxMNT_DETACH, lxCLONE_NEWNS, lxCLONE_NEWUSER = 100001, 100002, 100003, 0, 1, 2
)

func lxSetxattr(string, string, []byte, int) error        { return syscall.ENOSYS }
func lxGetxattr(string, string, []byte) (int, error)      { return 0, syscall.ENOSYS }
func lxListxattr(string, []byte) (int, error)             { return 0, syscall.ENOSYS }
func lxRemovexattr(string, string) error                  { return syscall.ENOSYS }
func lxFallocate(int, uint32, int64, int64) error         { return syscall.ENOSYS }
G
GOOS=freebsd GOARCH=amd64 CGO_ENABLED=0 go test -c -vet=off -gcflags=-e -o "$out" . 2>&1 | cut -c1-200 | head -60
