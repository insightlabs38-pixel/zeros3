#!/bin/bash
# qualfinal.sh: the final research patch applied to a disposable copy of the pin (/home/user/f34/disp): vet, focused
# affected-path tests with switches off, with C's read switches, with C + whole-serial; narrow race (F34 + seek index).
source /home/user/f34/env.sh; cd /home/user/f34/disp; T=/home/user/f34/stage/raw/tests
RE='^(TestF34|TestRepCodecSeek|TestRepCodecSeekable|TestB8Zip|TestAuthoritySeekableCodecReplay|TestDF10|TestRepZ4Model|TestModelRange|TestAuthorityNestedRangeExecution|TestAuthRangeExecutor|TestB9Exe|TestC11Gzip)'
C="ZEROS3_F34_ZIP_SEEK=1 ZEROS3_F34_SEEK_MEMO=1 ZEROS3_F34_NESTED_RANGES=1 ZEROS3_MODEL_RANGES=1"
W="ZEROS3_F34_ZIP_WHOLE_SERIAL=1"
{ echo "patch sha256 $(sha256sum /home/user/f34/draft/patches/f34-research-final.patch | cut -c1-16) on pin 619728c81"; go vet . && echo VET OK; } > $T/final.vet.txt 2>&1
go test -c -o /home/user/f34/bin/final.test . > $T/final.compile.txt 2>&1
go test -race -c -o /home/user/f34/bin/final.race.test . >> $T/final.compile.txt 2>&1
run() { out=$1; shift; (env "$@" /home/user/f34/bin/final.test -test.run "$RE" -test.timeout 2h -test.v 2>&1 | grep -E '^(---|ok|FAIL|PASS|panic)'; echo EXIT ${PIPESTATUS[0]}) > $T/$out; }
run final.off.txt X=0
run final.on.txt $C
run final.onw.txt $C $W
(env $C /home/user/f34/bin/final.race.test -test.run '^(TestF34|TestRepCodecSeekIndexIntegrity|TestB8ZipExact)$|^TestF34' -test.timeout 2h -test.v 2>&1 | grep -E '^(---|ok|FAIL|PASS|panic|WARNING: DATA RACE)'; echo EXIT ${PIPESTATUS[0]}) > $T/final.race.on.txt
(/home/user/f34/bin/final.race.test -test.run '^(TestF34ZipSeekExact|TestF34ZipSeekIntegrity|TestRepCodecSeekIndexIntegrity)$' -test.timeout 2h -test.v 2>&1 | grep -E '^(---|ok|FAIL|PASS|panic|WARNING: DATA RACE)'; echo EXIT ${PIPESTATUS[0]}) > $T/final.race.off.txt
echo done > $T/final.done
