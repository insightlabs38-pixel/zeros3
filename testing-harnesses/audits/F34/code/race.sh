#!/bin/bash
T=/home/user/f34/stage/raw/tests; cd /home/user/f34/lab
C="ZEROS3_F34_ZIP_SEEK=1 ZEROS3_F34_SEEK_MEMO=1 ZEROS3_F34_NESTED_RANGES=1 ZEROS3_MODEL_RANGES=1"
(env $C /home/user/f34/bin/qual.race.test -test.run '^(TestF34|TestRepCodecSeek|TestB8ZipExact)' -test.timeout 2h -test.v 2>&1 | grep -E '^(---|ok|FAIL|PASS|panic|WARNING: DATA RACE)'; echo EXIT ${PIPESTATUS[0]}) > $T/race.on.txt
(/home/user/f34/bin/qual.race.test -test.run '^(TestF34|TestRepCodecSeek)' -test.timeout 2h -test.v 2>&1 | grep -E '^(---|ok|FAIL|PASS|panic|WARNING: DATA RACE)'; echo EXIT ${PIPESTATUS[0]}) > $T/race.off.txt
echo done > $T/race.done
