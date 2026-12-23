#!/bin/sh
# The focused selection of DF149 on a built test binary, from the repository root. usage: focused.sh TEST_BINARY OUT [normal|retire]
[ "$3" = retire ] && export ZEROS3_G1_RETIRE_ALL=1
near='TestDF140.*|TestDF142MoveExact|TestDF143(HandoffCarriesVolumes|ProtectionRebuildsVolumes|AppendBesideVolumes)'
near="$near|TestSync_Discovery_.*|TestBulkDiscovery_.*|TestServe_SIG(INT|TERM)_IdleGracefulShutdown_RealProcess"
"$1" -test.v -test.timeout 5m -test.run '^(TestDF149.*|FuzzDF149LogRecord)$' > "$2.own" 2>&1 & a=$!
"$1" -test.v -test.timeout 5m -test.run "^($near)\$" > "$2.near" 2>&1; b=$?
wait $a; echo "exit own=$? near=$b"
grep -hE '^(--- |FAIL)' "$2.own" "$2.near" | sort -k3
