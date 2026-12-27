#!/bin/sh
# Lab inputs (public, redistributable): three releases of one Go program's dependencies and two of a Python job's, fetched
# once by the ecosystems' own tools into /tmp/lab2. Nothing here is a test; the lab reads only the result offline.
set -eu
L=${LAB:-/tmp/lab2}
mkdir -p "$L" && cd "$L"
export GOFLAGS=-modcacherw GOTOOLCHAIN=local
here=$(dirname "$0")
for g in 1 2 3; do mkdir -p app$g; cp "$here/app.go.txt" app$g/main.go; done
dl() { (cd app$1 && export GOMODCACHE=$L/mc$1 && go mod init example.com/app >/dev/null 2>&1; go get $2 >/dev/null; go mod tidy && go build -o /dev/null .); }
dl 1 "github.com/prometheus/client_golang@v1.19.1 github.com/spf13/cobra@v1.8.0 golang.org/x/text@v0.14.0"
dl 2 "github.com/prometheus/client_golang@v1.20.0 github.com/spf13/cobra@v1.8.1 golang.org/x/text@v0.16.0"
dl 3 "github.com/prometheus/client_golang@v1.20.5 github.com/spf13/cobra@v1.8.1 golang.org/x/text@v0.16.0"
mkdir -p py1 py2
printf 'requests==2.31.0\nrich==13.7.1\nnumpy==2.2.0\n' > py1/req.in
printf 'requests==2.32.3\nrich==13.9.4\nnumpy==2.2.1\n' > py2/req.in
for g in 1 2; do (cd py$g && uv pip compile -q --generate-hashes --python-version 3.13 req.in -o req.txt &&
  python3 -m pip download -q --no-deps --require-hashes -r req.txt -d wh --python-version 3.13 --only-binary=:all: --platform manylinux2014_x86_64); done
