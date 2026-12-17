# MA4778: clean peer replay payload-digest candidate

After exact MA4770 normal/race receipts, remove benchmark globals
and cache only the immutable payload digest within each existing
retry loop. Build/sign every request independently and retain
trackedBody, wait, deadlines, discovery, commit outcome and attempt
limits byte-for-byte. Exact signed 0 and 8 MiB attempts,
buffered/streamed and with/without 503, plus the DF124 replay and
early restore reply suites and separate retire-all controls.
Standalone DF123/124 stamp, both Linux artifacts and inverse.
