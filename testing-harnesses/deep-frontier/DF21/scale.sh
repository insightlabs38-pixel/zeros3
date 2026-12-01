#!/bin/sh
# DF21 A0 native scale panel of the integrated locator (see REPRODUCE.md).
# usage: scale.sh TESTBIN WORKDIR OUTDIR
# Runs one process per lane, in order, on the DF18 fixtures (4 Mi and
# 32 Mi records; inventories identical to DF18's). Each lane appends JSONL
# rows to OUTDIR/<lane>.log with /usr/bin/time receipts. Nothing else may
# run during the panel.
set -eu
bin=$1 work=$2 out=$3
mkdir -p "$out"
lane() { # name records env... -- profiles
	name=$1 n=$2; shift 2
	echo "== $name $(date -u +%FT%TZ)" >&2
	env ZEROS3_DF21_DIR="$work/s$n" ZEROS3_DF18_RECORDS="$n" "$@" \
		/usr/bin/time -v "$bin" -test.run '^TestDF21Scale$' -test.v -test.timeout=120m > "$out/$name.log" 2>&1 \
		|| echo "lane $name exit $?" >&2
}
bounded() { # name records limitMiB profiles
	name=$1 n=$2 mib=$3 prof=$4
	cg=/sys/fs/cgroup/memory/df21-$name
	mkdir -p "$cg"
	echo $((mib << 20)) > "$cg/memory.limit_in_bytes"
	echo "== $name $(date -u +%FT%TZ)" >&2
	sh -c "echo \$\$ > $cg/cgroup.procs; exec env ZEROS3_DF21_DIR=$work/s$n ZEROS3_DF18_RECORDS=$n ZEROS3_DF21_PROFILES=$prof \
		ZEROS3_DF18_LOOKUPS=50000 /usr/bin/time -v $bin -test.run '^TestDF21Scale\$' -test.v -test.timeout=60m" > "$out/$name.log" 2>&1 \
		|| echo "lane $name exit $?" >&2
	echo "oom $(grep oom_kill "$cg/memory.oom_control" || true) max_usage $(cat "$cg/memory.max_usage_in_bytes")" >> "$out/$name.log"
	rmdir "$cg" || true
}
# 4 Mi records: native calibration against DF18, then integrated.
lane native-4m 4194304 ZEROS3_LOCATOR_RESIDENT=0 ZEROS3_DF21_PROFILES=open
lane build-4m 4194304 ZEROS3_DF21_PROFILES=build,open
# 32 Mi records (33.9M with duplicates): integrated build, opens, lookups.
lane build-32m 33554432 ZEROS3_DF21_PROFILES=build,open
lane cold-32m 33554432 ZEROS3_DF21_PROFILES=cold-lookups
bounded m1024-32m 33554432 1024 open
bounded m384-32m 33554432 384 open
# Mutating lanes last: ingest +4 Mi with concurrent readers, retire, reopen.
lane ingest-4m 4194304 ZEROS3_DF21_PROFILES=ingest
lane ingest-32m 33554432 ZEROS3_DF21_PROFILES=ingest
echo "== done $(date -u +%FT%TZ)" >&2
