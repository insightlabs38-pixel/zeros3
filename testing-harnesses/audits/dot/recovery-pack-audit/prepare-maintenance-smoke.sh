#!/bin/bash
set -euo pipefail
if [[ $# != 3 ]];then echo "usage: $0 BASE.tar.gz ARCHIVE_FIXTURES GOROOT" >&2;exit 2;fi
home="$(cd "$(dirname "$0")" && pwd)"
t="$(mktemp -d /tmp/zeros3-prepare-proof.XXXXXX)"
trap 'rm -rf -- "$t"' EXIT
for pass in initial repeat;do
 echo "Prepare $pass"
 python3 "$home/prepare.py" "$1" "$2" "$3" "$t/work"
done
for stage in ma2854 ma2864 ma2868 ma2869 ma2870 ma2884 ma2896 ma2897 ma2899 ma2903 ma2906 ma2907 ma2908 ma2909 ma2911 ma2913 ma2916 ma2919 ma2920 ma2921 ma2923 ma2927 ma2928 ma2929 ma2930 lr808 lr815 lr817 ma2931 ma2932 ma2933 ma2934 ma2935 ma2936 ma2937 ma2938 ma2939 ma2940 ma2941 ma2942 ma2943 ma2944 ma2945 ma2946 ma2947 ma2948 ma2949 ma2950 ma2951 ma2952 ma2953 lr824 lr825;do
 test -d "$t/work/$stage/raw" && test -d "$t/work/$stage/src" && test -d "$t/work/$stage/tmp"
done
test -s "$t/work/ma2864/sealed-dense-locator-fence.patch"
test -s "$t/work/ma2860/raw/byte-proof.txt"
test -s "$t/work/ma2850/raw/summary.json"
test -s "$t/work/ma2897/sealed-df91-group-seal-fusion.patch"
test -s "$t/work/ma2899/sealed-df91-group-reclaim-scratch.patch"
test -s "$t/work/ma2906/raw/seed-accounting.json"
test -s "$t/work/ma2908/sealed-df91-skip-fully-live-group-rewrites.patch"
test -s "$t/work/ma2911/sealed-df91-typed-group-reclaim-scratch.patch"
test -s "$t/work/ma2916/compact_test.go"
test -s "$t/work/ma2909/sealed-df91-group-authority-audit-bundle.patch"
test -s "$t/work/ma2916/raw/native-proof.txt"
test -s "$t/work/ma2917/raw/native-proof.txt"
test -s "$t/work/ma2923/sealed-df91-group-bundle-with-reopen-and-tail.patch"
test -s "$t/work/ma2927/sealed-df91-authority-handle-close.patch"
test -s "$t/work/ma2930/compact_test.go"
test -s "$t/work/ma2929/sealed-df91-direct-authority-listing.patch"
test -s "$t/work/ma2930/raw/native-proof.txt"
test -s "$t/work/ma2933/raw/compact.log"
test -s "$t/work/ma2936/compact_test.go"
(cd "$t/work"; bash ma2884/upstream-overlay.sh; cat ma2884/raw/upstream-proof.txt)
if find "$t/work" -name run.exit -print -quit | grep -q .;then echo "unexpected native receipt";exit 2;fi
python3 "$home/resume-maintenance.py" "$t/work" >"$t/status"
cat "$t/status"
for stage in ma2923 ma2929 ma2930 ma2931 ma2932 ma2933 ma2934 ma2935 ma2936 ma2937 ma2938 ma2941 ma2942 ma2940 ma2943 ma2945 ma2946 ma2948 ma2949 ma2950 ma2951 ma2952; do
 grep -q "^$stage durable_reuse" "$t/status"
done
check="$t/work/ma2937/raw/compact.log"
cp "$check" "$t/receipt-copy"
printf 'changed test fixture receipt\n' >>"$check"
python3 "$home/resume-maintenance.py" "$t/work" |grep '^ma2937 receipt_diverged'
cmp -s "$check" "$t/receipt-copy" && exit 4
cp "$t/receipt-copy" "$check"
echo "Newest stage phase directories and durable byte oracles restored; no native passing marker fabricated."
