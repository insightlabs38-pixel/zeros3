#!/bin/bash
cd /home/user/wt-f22p
echo "== presize on: segment/journal/recovery/maintenance selection"; (time go test -count=1 -timeout 30m -run 'TestP1C|TestDF37|TestDF38|TestDF40|TestP3_|TestFB03|TestF22|TestB4|TestCrash|TestRecover|TestMultipart|TestJournal' . ) 2>&1 | grep -E '^(--- FAIL|FAIL|ok|panic)|real' 
echo "== presize off: same selection"; (time ZEROS3_SEG_PRESIZE=off go test -count=1 -timeout 30m -run 'TestP1C|TestDF37|TestDF38|TestDF40|TestP3_|TestFB03|TestF22|TestB4|TestCrash|TestRecover|TestMultipart|TestJournal' . ) 2>&1 | grep -E '^(--- FAIL|FAIL|ok|panic)|real'
echo "== race: concurrent segment paths"; (time go test -race -count=1 -timeout 30m -run 'TestP1C_GroupCommit|TestP1C_Readers|TestP1C_SharedReader|TestP1C_FailedBatch|TestDF37RotateConcurrentCommits|TestF22Presize(Open|Abandoned|Roll)' . ) 2>&1 | grep -E '^(--- FAIL|FAIL|ok|panic)|WARNING: DATA RACE|real'
echo "== vet"; go vet . && echo vet-ok
echo "== standalone build"; go build -o /tmp/z3-f22p-check . && echo build-ok
echo TESTS-DONE
