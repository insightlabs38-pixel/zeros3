#!/bin/bash
# Usage: bash access-build.sh REV OUTPUT. Separate signed and shape probes.
set -euo pipefail
bash "$(dirname "$0")/pinned-lab.sh" "$1" "$2" access
diff <(printf '%s\n' TestAstraAccess TestAstraShape) <("$2" -test.list '^(TestAstraAccess|TestAstraShape)$')
