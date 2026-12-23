#!/bin/bash
# Two arms built with access-build.sh. Initial and warm ELF decoder calls.
set -euo pipefail
unset ZEROS3_G1_RETIRE_ALL ZEROS3_WINDOW_CACHE_MIB ZEROS3_PIPE_WORKERS ACCESS_FILE
case "$3" in
 retired) export ZEROS3_G1_RETIRE_ALL=1 ;;
 native) ;;
 held) export ZEROS3_G1_RETIRE_ALL=1 ACCESS_FILE=pkg/tool/linux_amd64/vet ;;
 *) exit 2 ;;
esac
for arm in control trial trial control; do
 case $arm in control) bin=$1;; trial) bin=$2;; esac
 echo "arm=$arm set=$3"
 [[ $("$bin" -test.list '^TestAstraAccess$') == TestAstraAccess ]]
 "$bin" -test.run '^TestAstraAccess$'
done
