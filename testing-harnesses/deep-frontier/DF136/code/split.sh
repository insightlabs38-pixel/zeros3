# split.sh CORPUS: CORPUS-src and CORPUS-ctl, the described and the control objects of a set, as links
set -eu
for k in src ctl; do d=$1-$k; rm -rf "$d"; mkdir "$d"; awk -F'\t' -v k=$k '$5==k' "$1/MANIFEST.tsv" >"$d/MANIFEST.tsv"
	while IFS=$'\t' read -r n _ _ r _; do ln -s "$1/$n.bin" "$d/"; [ "$r" = - ] || for x in json sum; do ln -sf "$1/$r.$x" "$d/"; done; done <"$d/MANIFEST.tsv"; done
