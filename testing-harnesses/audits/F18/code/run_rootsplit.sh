#!/bin/bash
# F18 post-holdout decomposition (F18-I016): what one version costs as a root in the engine. For each version family
# of both splits, the newest version alone (the root under -order newest) is ingested and maintained CDC-only (the
# representation a root keeps in an optimized store), next to a 1-byte object for the store's fixed overhead.
# Compared with zstd -19 --long=27 of the same file (the control chains' reverse anchor). usage: run_rootsplit.sh SCRATCH
cd "$(dirname "$0")/.."
set -u
S=$1; C=$S/rootc; rm -rf "$C"; mkdir -p "$C/root/tiny"
printf 'x' > "$C/root/tiny/one@1"
{ printf 'family\tsplit\tkind\tname\tsize\tsha256\n'
  printf 'tiny\troot\tC\tone@1\t1\t%s\n' "$(sha256sum "$C/root/tiny/one@1" | cut -d' ' -f1)"
  for split in dev holdout; do
    for fam in $(awk -F'\t' -v s=$split '$3=="V"{print $1}' corpus/manifest-$split.tsv | sort -u); do
      row=$(awk -F'\t' -v f=$fam '$1==f && $3=="V"' corpus/manifest-$split.tsv | tail -1)
      name=$(cut -f4 <<<"$row"); mkdir -p "$C/root/$fam"; ln -sf "$PWD/corpus/$split/$fam/$name" "$C/root/$fam/$name"
      printf '%s\troot\t%s\n' "$fam" "$(cut -f3- <<<"$row")"
    done
  done; } > "$C/manifest-root.tsv"
for fam in $(cut -f1 "$C/manifest-root.tsv" | tail -n +2); do
  F18_CORPUS=$C F18_SPLIT=root F18_FAMILIES=$fam F18_STORE=$PWD/stores/root-$fam F18_OUT=$PWD/raw/ingest-rootsplit.jsonl \
    bin/f18.test -test.run '^TestF18Ingest$' -test.count=1 -test.timeout 0 >/dev/null
  code/run_matrix.sh bin/zeros3-base stores/root-$fam raw/rootsplit.jsonl \
    "root:$fam|F18_NOOPT=1,F18_READTEST=$PWD/bin/f18.test,F18_CORPUS=$C,F18_SPLIT=root,F18_FAMILIES=$fam|"
  rm -rf stores/root-$fam
  f=$(ls "$C/root/$fam"/* | head -1)
  z=$(zstd -q -19 --long=27 -c < "$f" | wc -c); g=$(gzip -9 -c < "$f" | wc -c)  # stdin: zstd skips symlinks
  printf '{"kind":"F18_ROOTSPLIT","family":"%s","name":"%s","logical":%d,"zstd19_long27":%d,"gzip9":%d}\n' \
    "$fam" "$(basename "$f")" "$(stat -L -c %s "$f")" "$z" "$g" >> raw/rootsplit.jsonl
done
echo "ROOTSPLIT-DONE $(date -u +%T)"
