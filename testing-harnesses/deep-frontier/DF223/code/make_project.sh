#!/usr/bin/env bash
# Two releases of a small upstream program, as a build leaves them. make_project.sh W
#   W/src{1,2}   gron v0.7.1 as published, then one edit (its version string)
#   W/mods       GOMODCACHE after `go mod download`: cache/download is a GOPROXY layout with the modules' zips and go.mod files
#   W/gocache    GOCACHE after both builds (W/gocache1: a copy after the first)
#   W/bin{1,2}   the programs; W/oci{1,2} OCI image layouts from docker build and docker save (base: distroless static, nonroot)
set -euo pipefail
W=$1
mkdir -p "$W"
export GOMODCACHE=$W/mods GOCACHE=$W/gocache GOFLAGS="-modcacherw -trimpath" CGO_ENABLED=0 GOTOOLCHAIN=local
t0() { T=$(date +%s.%N); }
t1() { python3 -c "import sys; print(round(float(sys.argv[2]) - float(sys.argv[1]), 3))" "$T" "$(date +%s.%N)"; }
[ -d "$W/src1" ] || { go mod download -json github.com/tomnomnom/gron@v0.7.1 >/dev/null
  cp -r "$GOMODCACHE/github.com/tomnomnom/gron@v0.7.1" "$W/src1"; chmod -R u+w "$W/src1"; }
rm -rf "$W/src2" && cp -r "$W/src1" "$W/src2"
sed -i 's/^var gronVersion = "dev"/var gronVersion = "0.7.1+df223"/' "$W/src2/main.go"
for v in 1 2; do
  t0; (cd "$W/src$v" && go mod download && go build -o "$W/bin$v/gron" .); echo "{\"step\": \"go build v$v\", \"s\": $(t1)}"
  [ $v = 1 ] && rm -rf "$W/gocache1" && cp -a "$W/gocache" "$W/gocache1"
  printf 'FROM gcr.io/distroless/static-debian12:nonroot\nCOPY gron /usr/bin/gron\nENTRYPOINT ["/usr/bin/gron"]\n' > "$W/bin$v/Dockerfile"
  docker build -q -t lab/gron:v$v "$W/bin$v" >/dev/null
  rm -f "$W/bin$v/Dockerfile" "$W/oci$v.tar" && docker save -o "$W/oci$v.tar" lab/gron:v$v
  rm -rf "$W/oci$v" && mkdir "$W/oci$v" && tar -C "$W/oci$v" -xf "$W/oci$v.tar" && rm "$W/oci$v.tar"
done
du -sb "$W"/{src1,mods/cache/download,gocache1,gocache,bin1,oci1,oci2} | awk '{printf "%s %.1f MB\n", $2, $1/1e6}'
