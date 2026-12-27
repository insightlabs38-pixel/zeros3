#!/bin/sh
# DF220: standard OCI clients against `zeros3 oci serve` with TLS and -auth, below an owner's prefix, and a plain registry as before.
# Needs: a built zeros3 ($Z3), openssl, oras, crane, docker with a running daemon. Everything on loopback, in $W.
set -u
Z3=${Z3:-zeros3}; W=${W:-/tmp/df220-clients}; rm -rf $W; mkdir -p $W/home $W/docker; cd $W
export AWS_ACCESS_KEY_ID=lab AWS_SECRET_ACCESS_KEY=labsecret AWS_REGION=us-east-1 HOME=$W/home DOCKER_CONFIG=$W/docker SSL_CERT_FILE=$W/cert.pem
openssl req -x509 -newkey ec -pkeyopt ec_paramgen_curve:P-256 -nodes -days 2 -subj /CN=127.0.0.1 \
  -addext "subjectAltName=IP:127.0.0.1" -addext "basicConstraints=critical,CA:TRUE" -keyout key.pem -out cert.pem 2>/dev/null
$Z3 serve -store store -addr 127.0.0.1:9101 -tls-cert cert.pem -tls-key key.pem >engine.log 2>&1 & E1=$!
sleep 1.5; E=https://127.0.0.1:9101
$Z3 owner create -endpoint $E team >/dev/null; $Z3 owner create -endpoint $E rival >/dev/null
T=$($Z3 oci create -endpoint $E -owner team); P=$($Z3 oci create -endpoint $E)
$Z3 oci serve -endpoint $E -owner team -tree $T -dir oci -listen 127.0.0.1:5145 -auth -tls-cert cert.pem -tls-key key.pem >reg.log 2>&1 & R1=$!
$Z3 oci serve -endpoint $E -tree $P -dir plain -listen 127.0.0.1:5146 >plain.log 2>&1 & R2=$!
sleep 1; R=127.0.0.1:5145
run() { echo "\$ $*"; "$@" 2>&1 | tail -${N:-3}; echo "  -> exit $?"; }
echo hello >a.txt; echo '{"spdxVersion":"SPDX-2.3"}' >sbom.json
echo "## TLS and -auth, owner team"
run oras push $R/team/app:v1 a.txt
echo labsecret | oras login -u lab --password-stdin $R >/dev/null 2>&1
run oras push $R/team/app:v1 a.txt
run oras attach --artifact-type application/spdx+json $R/team/app:v1 sbom.json
N=4 run oras discover $R/team/app:v1
run oras pull -o got $R/team/app:v1; cat got/a.txt
run oras cp -r --to-oci-layout $R/team/app:v1 lay:v1
run crane auth login -u lab -p labsecret $R
run crane manifest $R/team/app:v1
run crane digest $R/team/app:v1
mkdir -p img /etc/docker/certs.d/$R && cp cert.pem /etc/docker/certs.d/$R/ca.crt
head -c 3000000 /dev/urandom >img/blob.bin; seq 1 200000 >img/numbers.txt; printf 'FROM scratch\nCOPY blob.bin numbers.txt /data/\n' >img/Dockerfile
docker build -q -t $R/team/img:v1 img >/dev/null 2>&1
run docker push $R/team/img:v1
echo labsecret | docker login -u lab --password-stdin $R >/dev/null 2>&1
run docker push $R/team/img:v1
ID=$(docker image inspect --format '{{.Id}}' $R/team/img:v1); docker rmi -f $R/team/img:v1 >/dev/null
run docker pull $R/team/img:v1
echo "same image ID: $([ "$ID" = "$(docker image inspect --format '{{.Id}}' $R/team/img:v1)" ] && echo yes || echo no)"
run $Z3 oci verify -endpoint $E -owner team -tree $T -dir cli
echo "## another owner"
run $Z3 oci ls -endpoint $E -owner rival -tree $T -dir cli2
echo "## plain registry, no TLS, no credential (as before DF220)"
run oras push --plain-http 127.0.0.1:5146/app:v1 a.txt
run oras attach --plain-http --artifact-type application/spdx+json 127.0.0.1:5146/app:v1 sbom.json
run $Z3 oci push -endpoint $E -tree $P -dir cli3 lay copy
N=4 run oras discover --plain-http 127.0.0.1:5146/copy:v1
kill $R1 $R2 $E1; wait 2>/dev/null
