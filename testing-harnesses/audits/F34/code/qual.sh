#!/bin/bash
# qual.sh: affected-path qualification of the composed candidate (switches off and C switches on) + race on F34/seek tests
source /home/user/f34/env.sh; cd /home/user/f34/lab; T=/home/user/f34/stage/raw/tests
RE='^(TestF34|TestRepCodecSeek|TestRepCodecSeekable|TestB8Zip|TestAuthoritySeekableCodecReplay|TestDF10|TestRepZ4Model|TestModelRange|TestAuthorityNestedRangeExecution|TestAuthRangeExecutor|TestB9Exe|TestC11Gzip)'
go test -c -o /home/user/f34/bin/qual.test . > $T/compile.txt 2>&1
go test -race -c -o /home/user/f34/bin/qual.race.test . >> $T/compile.txt 2>&1
C="ZEROS3_F34_ZIP_SEEK=1 ZEROS3_F34_SEEK_MEMO=1 ZEROS3_F34_NESTED_RANGES=1 ZEROS3_MODEL_RANGES=1"
(/home/user/f34/bin/qual.test -test.run "$RE" -test.timeout 2h -test.v 2>&1 | grep -E '^(---|ok|FAIL|PASS|panic)'; echo EXIT $?) > $T/qual.off.txt
(env $C /home/user/f34/bin/qual.test -test.run "$RE" -test.timeout 2h -test.v 2>&1 | grep -E '^(---|ok|FAIL|PASS|panic)'; echo EXIT $?) > $T/qual.on.txt
(env $C /home/user/f34/bin/qual.race.test -test.run '^(TestF34|TestRepCodecSeek|TestB8ZipExact)' -test.timeout 2h -test.v 2>&1 | grep -E '^(---|ok|FAIL|PASS|panic|WARNING: DATA RACE)'; echo EXIT $?) > $T/race.on.txt
(/home/user/f34/bin/qual.race.test -test.run '^(TestF34|TestRepCodecSeek)' -test.timeout 2h -test.v 2>&1 | grep -E '^(---|ok|FAIL|PASS|panic|WARNING: DATA RACE)'; echo EXIT $?) > $T/race.off.txt
echo done > $T/qual.done
