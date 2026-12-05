fetch(){
 curl -fsSL --max-time 100 "$1" -o "fixtures/$2"
 printf '%s  %s\n' "$3" "fixtures/$2" | sha256sum -c -
}
fetch https://www.lua.org/ftp/lua-5.4.6.tar.gz lua.tar.gz 7d5ea1b9cb6aa0b59ca3dde1c6adcb57ef83a1ba8e5432c0ecd06bf439b3ad88
fetch https://www.lua.org/ftp/lua-5.4.7.tar.gz lua-next.tar.gz 9fbf5e28ef86c69858f6d3d34eccc32e911c1a28b4120ff3e84aaa70cfbf1e30
fetch https://nginx.org/download/nginx-1.27.3.tar.gz nginx.tar.gz ba23a9568f442036b61cd0e29bd66a47b90634efa91e0b2cf2d719057a9b7903
fetch https://github.com/meta/zstd/releases/download/v1.5.7/zstd-1.5.7.tar.gz zstd-source.gz eb33e51f49a15e023950cd7825ca74a4a2b43db8354825ac24fc1b7ee09e6fa3
for f in lua lua-next nginx;do gzip -dc "fixtures/$f.tar.gz" > "fixtures/$f.tar"; done
python3 - <<'PY'
from pathlib import Path
import gzip,random
p=Path('fixtures')
with gzip.open(p/'zstd-source.gz','rb') as f:(p/'zstd-src-fragment.tar').write_bytes(f.read(4<<20))
(p/'synthetic-unique.tar').write_bytes(random.Random(602005).randbytes(1<<20))
(p/'synthetic-repeat.tar').write_bytes(b''.join(b'blue-lime-gold-coral.'*57+str(i%19).encode() for i in range(1024)))
(p/'synthetic-raw-frame.tar').write_bytes(random.Random(196601).randbytes((p/'lua.tar').stat().st_size))
PY
for f in lua lua-next nginx zstd-src-fragment synthetic-unique synthetic-repeat synthetic-raw-frame; do
 case "$f" in lua|lua-next|synthetic-raw-frame) level=3;; nginx) level=7;; *) level=5;; esac
 zstd -q -f -T1 "-$level" --check "fixtures/$f.tar" -o "fixtures/$f.tar.zst"
done
sha256sum fixtures/* > raw/corpus.sha256
