#!/bin/bash
W="$1";P="$W/qwen572-study";D=/tmp/zs-zn7adaptive569-src;B=/tmp/zs-zn7adaptive569.test
echo "unit=572 start=$(date -u +%FT%TZ)"
sha256sum "$B" > "$P/test-binary.sha256"
if [ "$(cat "$P/acquisition.exit" 2>/dev/null)" != 0 ];then echo "corpus unavailable";echo 1 > "$P/panel.exit";exit 1;fi
(cd "$D"; GOMAXPROCS=2 GOGC=90 ZEROS3_BACKLOG_556_ROOT=/tmp/zs-qwen572 "$B" -test.run '^TestBacklogZN7Background569$' -test.v -test.timeout=25m)> "$P/panel.txt" 2>&1
r=$?;echo "$r"> "$P/panel.exit";echo "unit=572 terminal=$(date -u +%FT%TZ) panel=$r"
