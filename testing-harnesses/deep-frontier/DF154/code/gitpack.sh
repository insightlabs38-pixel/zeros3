#!/bin/bash
# gitpack.sh DIR N: the first N versions of a family as one path of a git repository, repacked with delta chains (window 10, depth 50), then
# reads of the newest, middle and oldest version. Prints the repack's times, pack KB, ms per read
g=$S/git-$(basename $1); mkdir -p $g; cd $g; git init -q . 2>/dev/null; git config user.name x; git config user.email x@x; git config core.bigFileThreshold 1g; git config gc.auto 0
if ! git rev-parse -q --verify HEAD > /dev/null; then for f in $(ls $1 | head -$2); do cp $1/$f body; git add body; git commit -qm $f; done; fi
time git repack -adfq --window=10 --depth=50 --threads=2; du -sk .git/objects/pack | cut -f1
for c in $(git rev-list HEAD | sed -n "1p;$(($2/2))p;$2p"); do s=$(date +%s%N); git cat-file blob $c:body | sha256sum > /dev/null; echo "read $((($(date +%s%N)-s)/1000000)) ms"; done
