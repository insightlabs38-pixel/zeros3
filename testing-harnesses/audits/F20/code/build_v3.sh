#!/bin/sh
# F20 build series v3 (research patch 3) into bin3: the default-flag series (e*) and the reproducible-flag
# series (r*: -trimpath -buildvcs=false), each from the same local commits in two worktree paths.
set -e
B=/home/user/f20/bin3; mkdir -p $B
E=/home/user/wt/eng; A=/home/user/wt/eng-alt
P=c3605a75; DOC=107569d7; CLI=092b82fd; M1=39a601f2; E3=c59fa2f0
b(){ git -C $1 checkout -q --detach $2 && (cd $1 && nice -n 5 go build $4 -o $B/$3 .); }
R="-trimpath -buildvcs=false"
b $E $P e0; b $E $P e0r; b $A $P e0p; b $E $DOC e1; b $E $CLI e2; b $E $M1 e3m; b $E $E3 e3
b $E $P r0 "$R"; b $A $P r0p "$R"; b $E $DOC r1 "$R"; b $E $CLI r2 "$R"; b $E $E3 r3 "$R"
cp /home/user/f20/bin2/f20apply.test /home/user/f20/bin2/f19read.test /home/user/f20/bin2/pcident $B/
cd $B && for f in e0 e0r e0p e1 e2 e3m e3 r0 r0p r1 r2 r3; do
  printf '%s\t%s\t%s\n' "$f" "$(sha256sum $f | cut -c1-16)" "$(go version -m $f | awk '/vcs.revision/{r=$2}/-trimpath/{t=$2}/-buildvcs/{v=$2}END{print r"\t"t"\t"v}')"
done | tee /home/user/f20/raw/builds-v3.tsv
