#!/bin/bash
# Use only ancestor blobs already in the pinned history. Data only.
set -euo pipefail
unset SIDE HOLD NOTRACE AUTH HISTORY2 PRIME_LONG FOOTPRINT ZEROS3_G1_RETIRE_ALL ZEROS3_WINDOW_CACHE_MIB
export VERSIONS=$(mktemp -d "${TMPDIR:?}/versions.XXXXXX")
export OBSERVE_XD=1 OBSERVE_WIN=1
pin=f668c49236441474132e17cf0bc7d65d3a42db9d
i=0
for ref in e00d657e8dedbd404197c7208f7387682378889b e8287d5713e25b58345e0d5306e30a1994bc1ce7 e89bcfb48c1a97ef43c3c23373cd5dd4ad7fbb90 06e2b9dda38e750dec5eec97804ce12a9b8eb350 "$pin"; do
 git merge-base --is-ancestor "$ref" "$pin"
 git show "$ref:zeros3.go" > "$VERSIONS/$i"
 i=$((i+1))
done
export CASES='rev0/0/1/48 rev1/277/1/144 rev2/1903/3/144 rev3/3381/2/94 rev4/0/3/72'
for arm in $3; do
 case "$arm" in control) bin=$1;; trial) bin=$2;; *) exit 2;; esac
 echo "arm=$arm HOLD=0 AUTH=1 NOTRACE=0 set=versions"
 "$bin" -test.run '^TestAstraLab$'
done
