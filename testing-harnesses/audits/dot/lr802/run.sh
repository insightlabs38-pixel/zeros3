#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."
sha256sum -c lr737/raw/references.sha256
python3 lr802/test_placement.py
python3 lr802/placement.py --labels curl_encoded lr737/tmp/curl-{19,20,21,22,23,24}-plain.refs >lr802/raw/curl-encoded.csv
python3 lr802/placement.py --labels curl_tar lr737/tmp/curl-{19,20,21,22,23,24}-gzip.refs >lr802/raw/curl-tar.csv
sha256sum lr802/raw/*.csv >lr802/raw/results.sha256
