set -eu
for v in $(env | grep -o "^AWS_[A-Z_]*"); do unset $v; done
Z=$1; W=$2; rm -rf "$W"; mkdir -p "$W"; cd "$W"; URL=http://127.0.0.1:9217
$Z serve -store st -addr 127.0.0.1:9217 >/dev/null 2>log & P=$!; trap 'kill $P 2>/dev/null; wait $P' EXIT
until $Z capture list -endpoint $URL >/dev/null 2>&1; do sleep 0.05; done
j() { python3 -c "import json,sys; d=json.load(sys.stdin); print(eval(sys.argv[1]))" "$1"; }
mkdir -p a/docs a/conf b/docs b/conf; echo one >a/docs/x; echo gone >a/docs/y; echo one >a/conf/c; echo two >b/docs/x; echo new >b/docs/z; echo three >b/conf/c
head -c 1048576 /dev/urandom >a.img; cp a.img b.img; printf two | dd of=b.img conv=notrunc seek=9000 bs=1 2>/dev/null
curl -fsS --noproxy '*' --aws-sigv4 aws:amz:us-east-1:s3 --user AKIAZEROS3EXAMPLE01:zeros3exampleSecretKeyForM1TestingOnly01 -H 'x-amz-content-sha256: UNSIGNED-PAYLOAD' -X PUT $URL/shop
$Z sync -endpoint $URL a/docs s3://shop/docs >/dev/null
TREE=$($Z tree import -endpoint $URL a/conf | j 'd["root"]["tree"]'); VOL=$($Z image capture -endpoint $URL a.img | j 'd["volume"]')
SERIES=$($Z capture create -endpoint $URL -name shop docs=s3://shop/docs db=volume:$VOL conf=tree:$TREE | j 'd["series"]')
S=$($Z stage create -endpoint "$URL" s3://shop/docs)
$Z stage put -endpoint "$URL" -mirror "$S" ./b/docs s3://shop/docs >/dev/null
$Z tree sync -endpoint "$URL" ./b/conf "$($Z stage tree -endpoint "$URL" "$S" $TREE)" >/dev/null
$Z image capture -endpoint "$URL" -volume "$($Z stage volume -endpoint "$URL" "$S" $VOL)" b.img >/dev/null
$Z stage check -endpoint "$URL" "$S" >/dev/null && $Z stage commit -endpoint "$URL" "$S" | j '"commit", d["commit"]["written"], d["commit"]["removed"], len(d["commit"]["roots"])'
$Z tree cat -endpoint $URL $TREE c
$Z capture revert -endpoint $URL -plan $SERIES@1 | j '"plan", d["written"], d["removed"], d["generations"], [(m["name"], m["status"], m.get("ranges")) for m in d["changes"]["members"]], d.get("refused")'
$Z capture revert -endpoint $URL $SERIES@1 | j '"revert", d["before"][-2:], d["restores"][-2:], d["capture"]["generation"]'
$Z tree cat -endpoint $URL $TREE c
$Z capture diff -endpoint $URL $SERIES@1 | j '"equal", d["equal"]'
$Z capture diff -endpoint $URL $SERIES@1 $SERIES@2 | j '"diff", [(m["name"], [(c["change"], c["path"]) for c in m.get("changes", [])]) for m in d["members"]]'
$Z capture revert -endpoint $URL -expect-generation 2 $SERIES@2 && exit 1 || echo "refused as it must be"
$Z tree revert -endpoint $URL -gen 2 $TREE | j '"tree", d["roots"][0]["generation"]'; $Z volume revert -endpoint $URL -gen 1 $VOL | j '"volume", d["roots"][0]["generation"]'
$Z capture keep -endpoint $URL -name keep $SERIES@2 >keep.json; K=$(j 'd["series"]' <keep.json)
$Z capture prune -endpoint $URL -keep 1 $SERIES | j '"pruned", d["captures"]'
$Z capture show -endpoint $URL $K | j '"kept", d.get("missing")'
$Z view run -endpoint $URL capture:$K -- sh -c 'echo "view $ZEROS3_VIEW_BUCKET" | cut -c1-9'
$Z capture delete -endpoint $URL $K >/dev/null; $Z capture list -endpoint $URL | j 'len(d), "series left"'
kill $P; wait $P 2>/dev/null || true; trap - EXIT
$Z tree revert -store st -gen 1 $TREE | j '"offline tree", d["generation"]'; $Z volume revert -store st -gen 2 $VOL | j '"offline volume", d["generation"]'
$Z capture revert -store st $SERIES@$($Z capture show -store st $SERIES | j 'd["generation"]') | j '"offline", d["generations"]'
$Z verify -store st -deep >/dev/null && echo verified
