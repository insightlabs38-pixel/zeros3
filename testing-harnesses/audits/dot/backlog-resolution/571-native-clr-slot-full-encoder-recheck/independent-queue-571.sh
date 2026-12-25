#!/bin/bash
W="$1";P="$W/clrslots571-study";D=/tmp/zs-clrslots568-src;B=/tmp/zs-clrslots568.test
echo "unit=571 start=$(date -u +%FT%TZ)"
sha256sum "$B" > "$P/test-binary.sha256"
(cd "$D"; GOMAXPROCS=2 GOGC=90 ZEROS3_BACKLOG_568_ROOT="$W/clr112-corpus" "$B" -test.run '^TestBacklogCLRSlots568$' -test.v -test.count=3 -test.timeout=25m)> "$P/panel.txt" 2>&1
r=$?;echo "$r"> "$P/panel.exit";echo "unit=571 terminal=$(date -u +%FT%TZ) panel=$r"
