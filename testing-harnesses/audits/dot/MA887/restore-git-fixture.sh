#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."
d=ma887/source/testing-harnesses
if [ -L "$d" ];then
 # Remove only this stage's link; leave the previous pinned bundle untouched.
 unlink "$d"
fi
mkdir -p "$d/z3/gitz3/testdata"
for f in sstz3 lz4z3;do
 [ -e "$d/z3/$f" ] || ln -s "$PWD/ma796/qual/testing-harnesses/z3/$f" "$d/z3/$f"
done
# Exact synthetic Git-only fixture from the MA820 generator, already used
# to qualify MA854 and MA865. It is deliberately not in the DF64 archive.
old=ma820/source/testing-harnesses/z3/gitz3/testdata/git-ofs.pack
gitfile="$d/z3/gitz3/testdata/git-ofs.pack"
printf '%s  %s\n' f6b82b73e9eb691ab1b47f958e4f9d3595ca97c96a86ca7aed2a0b4555df3e6c "$old" | sha256sum -c -
cp "$old" "$gitfile"
cmp "$old" "$gitfile"
sha256sum "$gitfile" >ma887/raw/short-fixture.txt
