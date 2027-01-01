#!/usr/bin/env bash
set -uo pipefail
cd "$(dirname "$0")/.."
# Initial failures were compilation only, exact missing test helper, no test ran.
# Retry unmodified source and regression code with the existing verified helper.
for n in 4968 4975 4977;do
 case "$n" in
  4968)f=run-4968-interval-compaction-reference.sh;;
  4975)f=run-4975-native-interval-tabix-reference.sh;;
  4977)f=run-4977-native-tar-member-reference.sh;;
 esac
 if test -f "studies/$n/out/native-reference.exit";then echo "$n receipt $(cat "studies/$n/out/native-reference.exit")";continue;fi
 grep -Fq 'PutObject undefined' "studies/$n/out/initial-helper-compile/native-reference-error.txt" || { echo "unexpected failure $n";continue; }
 bash "recovery-support/$f"
 echo "$n helper retry exit $?"
done
