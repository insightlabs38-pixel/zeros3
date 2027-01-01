#!/bin/sh
# DF248: the released command alone on whole published sets: import, exact search, export, and the judges of check.py. files.sh ZEROS3 IN WORK PYTHON
set -eu
z=$1; in=$2; w=$3; py=$4; here=$(dirname -- "$0"); rm -rf "$w"; mkdir -p "$w"
one() { # set type file metric queries
	printf '{"fields":[{"name":"id","type":"int32"},{"name":"v","type":"%s"}],"key":["id"]}' "$2" > "$w/$1.json"
	id=$("$z" typed create -store "$w/$1" "$w/$1.json" | sed -n 's/.*"id": "\(.*\)".*/\1/p')
	"$z" typed import-vectors -store "$w/$1" "$id" v "$in/$3" > /dev/null
	"$z" typed check -store "$w/$1" "$id" > /dev/null
	"$z" records scan -store "$w/$1" "$id" -prefix 0 -values > "$w/$1.blocks"
	"$py" -I "$here/check.py" blocks "$w/$1.blocks" "$in/$3"
	case $3 in
	*.npy) "$z" typed export-vectors -store "$w/$1" "$id" v "$w/$1.npy" > /dev/null
		"$py" -I -c 'import sys,numpy as np; a,b=(np.load(p,mmap_mode="r") for p in sys.argv[1:3]); assert a.dtype==b.dtype and np.array_equal(a,b); print("  exported", a.shape, a.dtype, "equal to the source")' "$w/$1.npy" "$in/$3" ;;
	*.npz) "$z" typed export-vectors -store "$w/$1" "$id" v "$w/$1.npz" > /dev/null
		"$py" -I -c 'import sys,numpy as np; a,b=(np.load(p) for p in sys.argv[1:3]); assert all(np.array_equal(a[k],b[k]) for k in ("indptr","indices","data","shape")); print("  exported CSR equal to the source")' "$w/$1.npz" "$in/$3" ;;
	esac
	if [ "$5" -gt 0 ]; then
		"$z" typed nearest -store "$w/$1" "$id" v -queries "$in/$1.test.npy" -limit "$5" -k 100 -metric "$4" > "$w/$1.hits"
		"$py" -I "$here/check.py" published "$w/$1.hits" "$in" "$1"
	fi
	rm -rf "$w/$1" "$w/$1".*
}
case ${5:-} in
"") one fashion "vector(float32,784)" fashion.train.npy l2sq 500; one nips "sparse(float32,12419)" nips.npz cosine 0; one kos "sparse(float32,6906)" kos.npz cosine 0
	one dbpedia "vector(float64,1536)" dbpedia.f64.npy cosine 0; one sift "vector(float32,128)" sift.train.npy l2sq 1000; one glove "vector(float32,100)" glove.train.npy cosine 200 ;;
esac
