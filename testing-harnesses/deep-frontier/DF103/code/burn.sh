#!/bin/bash
# burn.sh SECONDS: keep 8 CPU-bound threads busy
end=$((SECONDS+$1)); while [ $SECONDS -lt $end ]; do ./cal/cal 8 >/dev/null; done
