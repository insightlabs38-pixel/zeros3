#!/bin/bash
# validate.sh stage cache: a cached PASS must not survive a change of environment, fixture or toolchain input.
# usage: stage_cache.sh [OLD_VALIDATE_SH]   (from the repository root; uses the cheap `format` stage)
set -u
check() { # check SCRIPT LABEL
  local L; L=$(mktemp -d); export VALIDATE_LOG_DIR=$L
  bash "$1" format >/dev/null 2>&1
  a=$(bash "$1" format 2>&1 | grep -c 'cached pass')
  b=$(ZEROS3_Q1_PROBE=1 bash "$1" format 2>&1 | grep -c 'cached pass')
  echo probe > testdata/q1-stage-cache-probe.txt
  c=$(bash "$1" format 2>&1 | grep -c 'cached pass'); rm -f testdata/q1-stage-cache-probe.txt
  echo "$2: identical rerun cached=$a; ZEROS3_* env changed cached=$b; new fixture file cached=$c"
  rm -rf "$L"
}
[ -n "${1:-}" ] && check "$1" "old validate.sh"
check scripts/validate.sh "new validate.sh"
