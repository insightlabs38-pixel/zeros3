#!/bin/bash
set -euo pipefail
probe(){
 local p="$(mktemp -d "$1"/zs-clone-cap.XXXXXX)"
 local fsType status result
 fsType="$(stat -f -c %T "$p")"
 dd if=/dev/zero of="$p/source" bs=1M count=1 status=none
 if result="$(LC_ALL=C cp --reflink=always "$p/source" "$p/clone" 2>&1)";then
  cmp "$p/source" "$p/clone"
  test "$(stat -c %i "$p/source")" != "$(stat -c %i "$p/clone")"
  old="$(sha256sum "$p/source"|cut -d' ' -f1)"
  printf 'abc' | dd of="$p/clone" bs=1 seek=32 conv=notrunc status=none
  test "$(sha256sum "$p/source"|cut -d' ' -f1)" = "$old"
  status='supported with distinct inode and mutation isolation'
 else
  status="unsupported: ${result##*: }"
 fi
 printf 'scope=%s filesystem=%s %s\n' "$2" "$fsType" "$status"
 rm -f -- "$p/source" "$p/clone";rmdir "$p"
}
probe "$PWD" workspace
probe /tmp tmp
