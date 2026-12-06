#!/bin/sh
set -eu
cd "${1:-.}"
for trip in 'cmark commonmark/cmark 0.31.0' 'cmark commonmark/cmark 0.31.1' 'lz4 lz4/lz4 v1.9.4' 'lz4 lz4/lz4 v1.10.0' 'jq jqlang/jq jq-1.7.1' 'jq jqlang/jq jq-1.8.1' 'litestream benbjohnson/litestream v0.3.12' 'litestream benbjohnson/litestream v0.3.13'; do
 set -- $trip
 if [ ! -s "$1-$3.tgz" ]; then
  curl -fLsS --max-time 30 "https://codeload.github.com/$2/tar.gz/refs/tags/$3" -o "$1-$3.tgz"
 fi
done
