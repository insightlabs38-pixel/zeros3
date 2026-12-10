#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
{
 git --version
 sha256sum ma808/inputs/libarchive.tar.gz ma808/inputs/git.tar.gz
 python3 ma820/fixtures.py
} >ma820/raw/fixtures.log 2>&1
bash ma820/run.sh
