#!/bin/bash
# F30 trace capture: authentic syscall traces of real tools (strace), split
# into a development set and an untouched confirmation set.
set -e
OUT=${1:?out dir}
GOSRC=$(ls -d /home/user/go/pkg/mod/golang.org/toolchain@v0.0.1-go1.27.5.linux-amd64/src)
BOOK=/tmp/zeros3-perf-book
ST="strace -f -y -s 0 -qq"
FSCALLS=trace=%file,write,pwrite64,close,fsync,fdatasync,ftruncate,fchmod,chdir
BCALLS=trace=openat,pwrite64,write,fsync,fdatasync,lseek,close,fallocate

fs() { # name, command...
  local n=$1; shift
  rm -rf /tmp/f30t; mkdir -p /tmp/f30t; cd /tmp/f30t
  $ST -e $FSCALLS -o $OUT/fs_$n.strace "$@" > /dev/null 2>&1
  cd /; echo "fs $n: $(wc -l < $OUT/fs_$n.strace) lines"
}
blk() {
  local n=$1; shift
  rm -rf /tmp/f30b; mkdir -p /tmp/f30b; cd /tmp/f30b
  $ST -e $BCALLS -o $OUT/blk_$n.strace "$@" > /dev/null 2>&1
  cd /; echo "blk $n: $(wc -l < $OUT/blk_$n.strace) lines"
}

if [ "$2" != confirm-only ]; then
# --- development set
tar -C $GOSRC -cf /tmp/f30-net.tar net/http
fs dev_tar_extract tar -xf /tmp/f30-net.tar
fs dev_git_commit bash -c 'tar -xf /tmp/f30-net.tar && git init -q . && git add -A && git -c user.name=x -c user.email=x@x commit -qm init && git -c user.name=x -c user.email=x@x commit -q --allow-empty -m two'
blk dev_sqlite_insert python3 -I -c '
import sqlite3, random
random.seed(1)
c = sqlite3.connect("/tmp/f30b/t.db"); c.execute("pragma journal_mode=delete")
c.execute("create table t(k integer primary key, v blob)")
for i in range(300):
    with c:
        for j in range(20):
            c.execute("insert or replace into t values(?,?)", (random.randrange(20000), random.randbytes(random.randrange(50,400))))
'
mkdir -p /tmp/f30-tree1 && tar -C /tmp/f30-tree1 -xf /tmp/f30-net.tar
blk dev_mke2fs mke2fs -q -t ext4 -d /tmp/f30-tree1 -F /tmp/f30b/img.db 96M

fi
# --- confirmation set (captured now, not opened until the rules are frozen)
tar -C $GOSRC -cf /tmp/f30-crypto.tar crypto
rm -rf /tmp/f30-src && mkdir -p /tmp/f30-src && (cd /tmp/f30-src && git init -q . && for d in sha256 aes cipher ecdsa; do mkdir -p $d && cp -r $GOSRC/crypto/$d/. $d/ && git add -A && git -c user.name=x -c user.email=x@x commit -qm $d; done)
fs confirm_git_clone_checkout bash -c "git clone -q --no-hardlinks /tmp/f30-src clone && cd clone && git checkout -q HEAD~3 && git checkout -q -"
fs confirm_tar_extract_rm bash -c 'tar -xf /tmp/f30-crypto.tar && rm -rf crypto/internal'
blk confirm_sqlite_update python3 -I -c '
import sqlite3, random
random.seed(2)
c = sqlite3.connect("/tmp/f30b/u.db"); c.execute("pragma journal_mode=truncate")
c.execute("create table t(k integer primary key, a int, v blob)"); c.execute("create index ia on t(a)")
with c:
    for i in range(5000): c.execute("insert into t values(?,?,?)", (i, random.randrange(1000), random.randbytes(120)))
for i in range(400):
    with c:
        for j in range(5): c.execute("update t set a=?, v=? where k=?", (random.randrange(1000), random.randbytes(random.randrange(60,240)), random.randrange(5000)))
'
mkdir -p /tmp/f30-tree2 && tar -C /tmp/f30-tree2 -xf /tmp/f30-crypto.tar
blk confirm_mke2fs mke2fs -q -t ext4 -d /tmp/f30-tree2 -F /tmp/f30b/img.db 128M
rm -rf /tmp/f30t /tmp/f30b /tmp/f30-tree1 /tmp/f30-tree2 /tmp/f30-src
cd $OUT && sha256sum *.strace > SHA256SUMS
