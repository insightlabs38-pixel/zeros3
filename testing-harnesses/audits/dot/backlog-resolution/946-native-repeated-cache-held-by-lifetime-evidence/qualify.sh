#!/bin/bash
# Candidate is held before this expensive rerun: 950's actual native request
# lifetimes demonstrated zero eligible repeated demands in 21 supported cases.
# The full qualification recipe remains available in qualify-if-resumed.sh.
printf '%s\n' 'HELD: 950 found no actual request-local repeated-record demand; no further qualification was run. Preserved candidate and initial test results.' > "$1/reprepeat946-native/qualification-held.txt"
exit 0
