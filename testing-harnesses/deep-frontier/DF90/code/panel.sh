#!/usr/bin/env bash
# panel.sh BIN STORE OUT [COMP]: the DF90 operation panel on STORE (snapshots in STORE.snaps, oldest first;
# base = second to last, target = last). Each operation runs as its own process under meas.py; with
# PROF=1 each writes CPU and allocation profiles OUT.<op>.cpu/.mem. COMP is auto (default) or off.
# Ops: full export, verify, import into an empty store, import into a store holding the base, thin
# (v1) and changes-only (v2) export, their verified inspect against the source store, and their import
# over the base. Every import is followed by an independent check (verify -deep is not run here).
set -u
BIN=$1 S=$2 OUT=$3 COMP=${4:-auto}
M="python3 $(dirname "$0")/meas.py"
mapfile -t SN < "$S.snaps"; T=${SN[-1]}; B=${SN[-2]}
W=$(mktemp -d "${TMPDIR:-/tmp}/df90p.XXXX")
# SEG=1 LAB=lab.test: destination stores start at the segment format level (as after any small write).
seg() { [ "${SEG:-0}" = 1 ] && DF90_STORE="$1" "$LAB" -test.run '^TestDF90LabSegLevel$' >/dev/null; return 0; }
for d in d1 d2; do seg "$W/$d"; done
run() { local op=$1; shift; local env=(); [ "${PROF:-0}" = 1 ] && env=(DF90_CPUPROF=$OUT.$op.cpu DF90_MEMPROF=$OUT.$op.mem)
  sync; env "${env[@]}" $M "$op" -- "$@" | tee -a "$OUT.jsonl"; }
run full_export  "$BIN" bundle export -store "$S" -snapshot "$T" -out "$W/t.zs3b" -compression "$COMP"
run full_export_base "$BIN" bundle export -store "$S" -snapshot "$B" -out "$W/b.zs3b" -compression "$COMP"
run full_verify  "$BIN" bundle inspect -verify -in "$W/t.zs3b"
run import_empty "$BIN" bundle import -store "$W/d1" -in "$W/t.zs3b"
"$BIN" bundle import -store "$W/d2" -in "$W/b.zs3b" >/dev/null
cp -a "$W/d2" "$W/d3"; cp -a "$W/d2" "$W/d4"
run import_populated "$BIN" bundle import -store "$W/d2" -in "$W/t.zs3b"
run thin_export  "$BIN" bundle export -store "$S" -base-snapshot "$B" -snapshot "$T" -out "$W/t.zs3d" -compression "$COMP"
run changes_export "$BIN" bundle export -store "$S" -base-snapshot "$B" -snapshot "$T" -changes-only -out "$W/c.zs3d" -compression "$COMP"
run thin_verify  "$BIN" bundle inspect -verify -in "$W/t.zs3d" -base-store "$S"
run changes_verify "$BIN" bundle inspect -verify -in "$W/c.zs3d" -base-store "$S"
run thin_import  "$BIN" bundle import -store "$W/d3" -in "$W/t.zs3d"
run changes_import "$BIN" bundle import -store "$W/d4" -in "$W/c.zs3d"
{ echo "{\"label\":\"sizes\",\"full\":$(stat -c%s "$W/t.zs3b"),\"thin\":$(stat -c%s "$W/t.zs3d"),\"changes\":$(stat -c%s "$W/c.zs3d"),"\
"\"d1_kb\":$(du -sk "$W/d1"|cut -f1),\"d2_kb\":$(du -sk "$W/d2"|cut -f1),\"d3_kb\":$(du -sk "$W/d3"|cut -f1),"\
"\"d1_files\":$(find "$W/d1" -type f|wc -l),\"d3_files\":$(find "$W/d3" -type f|wc -l)}"; } | tee -a "$OUT.jsonl"
# Equivalence: every artifact and imported descriptor hash, for old/new comparison.
( cd "$W"; sha256sum t.zs3b t.zs3d c.zs3d; for d in d1 d2 d3 d4; do sha256sum $d/snapshots/*.snap | sed "s|$d/||"; done ) > "$OUT.sums"
[ -n "${KEEP:-}" ] && { rm -rf "$KEEP"; mv "$W" "$KEEP"; } || rm -rf "$W"
