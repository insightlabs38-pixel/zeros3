#!/usr/bin/env bash
# Public fixed Debian artifacts, extracted to a private study directory only.
set -euo pipefail
d="${1:?target dir}";mkdir -p "$d"
base=https://deb.debian.org/debian/pool/main/u/util-linux
curl -fLsS "$base/fdisk_2.41.5-0+deb13u1_amd64.deb" -o "$d/fdisk.deb"
curl -fLsS "$base/libfdisk1_2.41.5-0+deb13u1_amd64.deb" -o "$d/libfdisk.deb"
(cd "$d";printf '%s\n' '7f37094ca3f63c3a07b4431532b0bcc4aa64291e75c48cabebf41bf42ad706b1  fdisk.deb' '7f96d173cc01787201691f80ca9b335b8c7d6cdcc6fb81011302d4a005ff5089  libfdisk.deb' | sha256sum -c -)
dpkg-deb -x "$d/fdisk.deb" "$d/extract"
dpkg-deb -x "$d/libfdisk.deb" "$d/extract"
LD_LIBRARY_PATH="$d/extract/usr/lib/x86_64-linux-gnu" "$d/extract/usr/sbin/sfdisk" --version
