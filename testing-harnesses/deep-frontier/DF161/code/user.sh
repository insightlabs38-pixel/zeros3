# a mount by a user without privileges, through fusermount3
cd $(dirname $0); mount -t tmpfs none /mnt; cp ../tools/fusermount3 ../hold/z3 /mnt/; chmod 4755 /mnt/fusermount3; mkdir /mnt/u; chown 65534 /mnt/u
mkdir /mnt/src; cp -r devsrc/src/net/http /mnt/src/; chmod -R a+rX /mnt/src
mknod /mnt/fuse c 10 229; chmod 666 /mnt/fuse; mount --bind /mnt/fuse /dev/fuse; cp -a /etc /mnt/etc 2>/dev/null; ln -sf /proc/self/mounts /mnt/etc/mtab; mount --bind /mnt/etc /etc
setpriv --reuid 65534 --regid 65534 --clear-groups env HOME=/mnt/u PATH=/mnt:/usr/bin:/bin sh -c '
cd /mnt/u; id -u; mkdir m; z3 tree create -store st > c.json; cp -r /mnt/src/http h; ID=$(z3 tree import -store st h | grep -o "\"tree\": \"[^\"]*" | cut -d\" -f4); z3 mount -rw -store st tree:$ID m & sleep 0.8; grep zeros3 /proc/self/mounts; diff -r h m && echo same; echo x > m/new; cp m/server.go m/copy; ls -ln m | head; fusermount3 -u m; wait; z3 mount -store st tree:$ID m & P=$!; sleep 0.6; cat m/new; kill $P; wait; echo done'
