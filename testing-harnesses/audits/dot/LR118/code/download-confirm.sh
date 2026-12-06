#!/usr/bin/env bash
set -euo pipefail
cd "${1:?supply corpus directory}"
curl --fail --location --silent --show-error --max-time 40 -o curl-8.12.1.tar.gz https://curl.se/download/curl-8.12.1.tar.gz
curl --fail --location --silent --show-error --max-time 40 -o curl-8.13.0.tar.gz https://curl.se/download/curl-8.13.0.tar.gz
curl --fail --location --silent --show-error --max-time 40 -o libarchive-v3.7.8.tgz https://codeload.github.com/libarchive/libarchive/tar.gz/refs/tags/v3.7.8
curl --fail --location --silent --show-error --max-time 40 -o libarchive-v3.8.1.tgz https://codeload.github.com/libarchive/libarchive/tar.gz/refs/tags/v3.8.1
sha256sum curl-8*.tar.gz libarchive-*.tgz
