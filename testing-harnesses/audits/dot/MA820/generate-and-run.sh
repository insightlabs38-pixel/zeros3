#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
# Lease local to native audit execution; compiles/tests in separate command
# namespaces still share flock on this file. Recheck receipt after acquisition.
exec 9>native-stage-0329.lock
flock -w 600 9
trap 'rc=$?; if [ ! -f ma820/run.exit ];then printf "%s\n" "$rc" >ma820/run.exit.tmp;mv -f ma820/run.exit.tmp ma820/run.exit;fi' EXIT

if [ -f ma820/run.exit ] && [ "$(cat ma820/run.exit)" = 0 ];then exit 0;fi
if [ ! -f ma820/raw/fixtures.log ] ||
   [ "$(grep -Ec '^(git|libarchive) (ofs|ref) [0-9]+' ma820/raw/fixtures.log)" != 4 ] ||
   [ ! -s ma820/source/testing-harnesses/z3/gitz3/testdata/git-ofs.pack ] ||
   [ ! -s ma820/source/testing-harnesses/z3/gitz3/testdata/libarchive-ref.pack ];then
 {
  git --version
  sha256sum ma808/inputs/libarchive.tar.gz ma808/inputs/git.tar.gz
  python3 ma820/fixtures.py
 } >ma820/raw/fixtures.log 2>&1
fi
bash ma820/run.sh
