#!/usr/bin/env bash
set -euo pipefail
# Run in the existing unit094 ext94 fixture directory, with the pinned
# e2fsprogs tooling, original imageA.ext4 and authentic treeB available.
# All writes are to newly created, owned offline image copies.
test ! -e sector100/a1.ext4
mkdir -p sector100
printf 'cache-size=64\nmode=archive\n' >sector100/config-a.txt
printf 'cache-size=96\nmode=archive\n' >sector100/config-b.txt
cp --sparse=always imageA.ext4 sector100/a1.ext4
printf '%s\n' 'mkdir /workspace-cache' 'write sector100/config-a.txt /workspace-cache/config' 'set_inode_field /src/new.go mode 0100640' 'set_inode_field /src/new.go mtime 1767225700' >sector100/edit1.txt
export LD_LIBRARY_PATH="$PWD/tool/usr/lib/x86_64-linux-gnu"
tool/usr/sbin/debugfs -w -f sector100/edit1.txt sector100/a1.ext4 >sector100/edit1.log 2>&1
cp --sparse=always sector100/a1.ext4 sector100/a2.ext4
printf '%s\n' 'rm /src/old.go' 'write treeB/src/new.go /src/old.go' 'write sector100/config-b.txt /workspace-cache/config2' >sector100/edit2.txt
tool/usr/sbin/debugfs -w -f sector100/edit2.txt sector100/a2.ext4 >sector100/edit2.log 2>&1
cp --sparse=always sector100/a2.ext4 sector100/a3.ext4
printf '%s\n' 'rm /workspace-cache/config' 'write sector100/config-b.txt /workspace-cache/config' 'set_inode_field /src/new.go mtime 1767225800' >sector100/edit3.txt
tool/usr/sbin/debugfs -w -f sector100/edit3.txt sector100/a3.ext4 >sector100/edit3.log 2>&1
for x in 1 2 3; do
 tool/usr/sbin/e2fsck -fn "sector100/a$x.ext4" >"sector100/fsck$x.txt" 2>&1
 echo 0 >"sector100/fsck$x.exit"
done
sha256sum imageA.ext4 sector100/a*.ext4 >sector100/images.sha256
