#!/bin/bash
W="$1";G="$2";P="$W/catkeys1021-study";D=/tmp/zs-catkeys1021-qual
# SHA256 has no shared section by native policy. Retain attempted receipt and use
# distinct sha512-256 native hash for intended high-sharing holdout. No assertion removed.
for f in qual.txt qual.exit qual-build.txt qual-build.exit;do if [ -f "$P/$f" ];then cp "$P/$f" "$P/sha256-control-$f";fi;done
cp "$P/zeros3_backlog_catfixtures1021_holdout_test.go" "$D/"
exec bash "$P/qualify-no-identity-repeat.sh" "$W" "$G"
