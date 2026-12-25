#!/bin/bash
set -euo pipefail
[[ $("$1" -test.list '^TestAstraPackedCensus$') == TestAstraPackedCensus ]]
case $2 in
 native) ;;
 held)
   scratch=$(mktemp -d "${TMPDIR:?}/census.XXXXXX")
   mkdir "$scratch/bin"
   ln -s "$(go env GOROOT)/pkg/tool/linux_amd64/vet" "$scratch/bin/go"
   export GOROOT=$scratch GOMAXPROCS=2;;
 *) exit 2;;
esac
"$1" -test.run '^TestAstraPackedCensus$' -test.v
