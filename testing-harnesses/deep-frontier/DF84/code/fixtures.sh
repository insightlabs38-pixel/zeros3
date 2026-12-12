#!/bin/bash
# fetch authentic large-object histories (public release artifacts) into /home/user/fx/dl
set -u
D=/home/user/fx/dl; cd $D
g() { [ -s "$2" ] || curl -sSfL --retry 3 -o "$2.part" "$1" && mv "$2.part" "$2" 2>/dev/null; [ -s "$2" ] && echo "ok $2" || echo "FAIL $1"; }
for v in 0 1 2 3 4 5; do g https://dl.k8s.io/release/v1.30.$v/bin/linux/amd64/kubectl kubectl-1.30.$v; done
for v in 0 1 2 3 4; do g https://www.python.org/ftp/python/3.12.$v/Python-3.12.$v.tgz Python-3.12.$v.tgz; done
for v in 0 1 2 3; do g https://dl.google.com/go/go1.24.$v.linux-amd64.tar.gz go1.24.$v.tgz; done
for v in 0 1 2 3 4 5; do g https://releases.hashicorp.com/terraform/1.9.$v/terraform_1.9.${v}_linux_amd64.zip tf-1.9.$v.zip; done
for v in 0 1 2 3 4; do g https://nodejs.org/dist/v22.$v.0/node-v22.$v.0-linux-x64.tar.xz node-22.$v.0.txz; done
for v in 0 1 2 3; do g https://ftp.postgresql.org/pub/source/v16.$v/postgresql-16.$v.tar.bz2 pg-16.$v.tbz; done
echo DONE
# derived objects (/home/user/fx/obj): tarballs decompressed to .tar (py, go, pg); kubectl as is; terraform and node: the main binary (unzip / tar -xJ bin/node)
# manifests /home/user/fx/mf/<family>.tsv: "key<TAB>path" per version, oldest first; gotgz = go*.tgz as is; blk48 = genblk.py
