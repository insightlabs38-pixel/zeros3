#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
d=$1;bash studies/4178/acquire-initial.sh "$d"
(cd "$d";sha256sum -c /tmp/zs-resume/studies/4178/out/source.sha256)
