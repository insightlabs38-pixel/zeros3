#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
mkdir -p tmp/c-control
cat >tmp/c-control/fixture.c <<'C'
#include <stdint.h>
#include <stdio.h>
volatile const unsigned char contents[4*1024*1024] = {1, 9, 8, 4};
int main(int argc, char **argv) {
    (void)argv;
    return printf("%u\n", (unsigned)contents[(uint32_t)argc % sizeof(contents)]) < 0;
}
C
cc -O2 -s -Wl,--build-id=none -o tmp/c-control/native-c.bin tmp/c-control/fixture.c
python3 - <<'PY'
import hashlib,json
from pathlib import Path
p=Path('tmp/c-control/native-c.bin')
d=p.read_bytes()
(p.parent/'manifest.json').write_text(json.dumps([dict(name='x86-64-c-without-go',path=p.name,bytes=len(d),sha256=hashlib.sha256(d).hexdigest(),supported=False)],indent=2)+'\n')
PY
for k in stock combined; do
  MA69_FIXTURES="$PWD/tmp/c-control" MA69_TIGHT_PREFIX=0 "tmp/$k/engine.test" -test.run '^TestMA69Native$' -test.v >"raw/c-control-$k.txt"
done
