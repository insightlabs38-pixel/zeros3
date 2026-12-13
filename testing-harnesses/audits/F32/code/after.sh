#!/bin/bash
# after.sh LOG CMD...: wait until a matrix log says done, then run CMD
while ! grep -q " done" "$1" 2>/dev/null; do sleep 30; done; shift; "$@"
