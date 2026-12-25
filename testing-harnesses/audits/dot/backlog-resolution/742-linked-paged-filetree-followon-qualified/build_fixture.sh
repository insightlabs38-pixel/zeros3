#!/usr/bin/env bash
set -euo pipefail
# Run from ext94/ adjacent to the pinned prior audit corpora. This creates
# ordinary owned image files only; no mount, loop device, or system install.
test ! -e imageA.ext4 && test ! -e imageB.ext4
mkdir -p pkg
(
 cd pkg
 for name in e2fsprogs libext2fs2t64 libss2; do
   curl -fsSL --max-time 60 "https://deb.debian.org/debian/pool/main/e/e2fsprogs/${name}_1.47.2-3+b12_amd64.deb" -o "${name}.deb"
 done
 cat >SHA256SUMS <<'SUM'
e9e638eb3e22b5f14d01ce0b28aa512a5a22fcc0e70d1c733444579b67ea236b  e2fsprogs.deb
9f5783fa48239e42260d41846fbc6c8b19c233251063524456096195660eaa09  libext2fs2t64.deb
c5d38d71984c1bf774c1254238636e605fc4e0dc24d853f709921eb740327f4a  libss2.deb
SUM
 sha256sum -c SHA256SUMS
 for f in *.deb; do dpkg-deb -x "$f" ../tool; done
)
mkdir -p treeA/{src,bin,data} treeB/{src,bin,data}
ln ../wholetrace47/corpus/f6020da0439d4ae0cfb017bd66b943afba88cefd.go.txt treeA/src/old.go
ln ../wholetrace47/corpus/410606201f1b97f87b007ecedd0cd6629031b185.go.txt treeA/src/new.go
ln ../exe71/410606201f1b97f87b007ecedd0cd6629031b185/zeros3 treeA/bin/zeros3
cp -al ../ref64-structured/cldr-dates/01/main treeA/data/cldr
cp -al ../ref72-structured/gateway-crd/01/config treeA/data/gateway
ln ../wholetrace47/corpus/410606201f1b97f87b007ecedd0cd6629031b185.go.txt treeB/src/old.go
ln ../wholetrace47/corpus/6a8f18084021014b79f5b379c56c77554baa746e.go.txt treeB/src/new.go
ln ../exe71/6a8f18084021014b79f5b379c56c77554baa746e/zeros3 treeB/bin/zeros3
cp -al ../ref64-structured/cldr-dates/02/main treeB/data/cldr
cp -al ../ref72-structured/gateway-crd/05/config treeB/data/gateway
for x in A B; do
 truncate -s 96M "image$x.ext4"
 E2FSPROGS_FAKE_TIME=1767225600 MKE2FS_CONFIG="$PWD/tool/etc/mke2fs.conf" LD_LIBRARY_PATH="$PWD/tool/usr/lib/x86_64-linux-gnu" tool/usr/sbin/mke2fs -q -t ext4 -b 4096 -U "11111111-1111-4111-8111-11111111111$([ "$x" = A ] && echo 1 || echo 2)" -E lazy_itable_init=0,lazy_journal_init=0 -d "tree$x" -F "image$x.ext4" >"image$x-build.txt" 2>&1
 echo 0 >"image$x-build.exit"
done
python extent_catalog.py >catalog.txt 2>&1
echo 0 >catalog.exit
sha256sum image*.ext4 >image-sha256.txt
