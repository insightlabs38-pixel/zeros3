#!/usr/bin/env bash
# validate.sh -- aggregate ZeroS3 validation gates.
#
#   scripts/validate.sh normal   format/vet/module checks, full root tests,
#                                static map checks, s3+sync harness groups,
#                                reproducible build
#   scripts/validate.sh heavy    race tests, pack/compression crash matrix,
#                                multi-GiB repack, compaction and pack
#                                compression harnesses, 5M-record locator scale,
#                                bulk-transfer request/RTT benchmark,
#                                history prune lifecycle
#   scripts/validate.sh index    locator semantic/differential tests only
#   scripts/validate.sh bulk     bulk framing/protocol tests plus the sync,
#                                replicate, restore and repair suites
#   scripts/validate.sh history  history prune planner/journal/crash/reclamation tests
#   scripts/validate.sh history-life  black-box prune lifecycle harness (gc + repack)
#   scripts/validate.sh tier     hot/warm/cold tier unit, crash and CLI tests (fast)
#   scripts/validate.sh tier-life  black-box tier lifecycle harness (compact -tier,
#                                tier move, prune + gc/repack, v1-v5 format compat)
#   scripts/validate.sh tier-policy  content-aware tier policy: rule resolution, persistence,
#                                hottest-reference target computation (seconds)
#   scripts/validate.sh tier-rebalance  tier rebalance planner/executor/crash tests plus the
#                                black-box rebalance scenario (browser + checkpoint)
#   scripts/validate.sh cas-batch  grouped loose-CAS publication: batch/barrier/crash/concurrency tests,
#                                real-process kill, bulk-upload batching (under a minute)
#   scripts/validate.sh bundle  portable snapshot bundles: format/parser matrix, export/import,
#                                idempotence, collisions, crash matrix, grouped CAS publication (seconds)
#   scripts/validate.sh bundle-life  bundle scenarios: browser/checkpoint round trips, source deletion + GC,
#                                real-process kill during import
#   scripts/validate.sh bundle-scale  chunk-planner scale sanity (1M synthetic descriptors)
#   scripts/validate.sh bundle-delta  delta (.zs3d) bundles: parser matrix, base-inventory planner, export/import,
#                                base identity, chains, base-ref corruption, crash matrix, CLI (seconds)
#   scripts/validate.sh bundle-delta-life  delta scenarios: browser revision, 128 MiB checkpoint chain, CDC shift,
#                                real-process kill during delta import
#   scripts/validate.sh bundle-delta-scale  delta merge sanity (1M base x 1M target descriptors, no payload)
#   scripts/validate.sh locality  pack locality: layout planner/root-order tests, maintenance order preservation
#                                (repack/rebalance), coalesced packed-run reads incl. corruption fallback (seconds)
#   scripts/validate.sh direct-pack        direct pack ingest: writer, selection, tail, dedup, concurrency, multipart
#   scripts/validate.sh direct-pack-life   direct pack ingest: crash matrix, failed requests, real kill, gc/repack/tier/bundle
#   scripts/validate.sh direct-pack-bench  3df362b baseline vs current 256 MiB PUT (+compact), compressible, checkpoint, multipart, small
#   scripts/validate.sh locality-bench  baseline (Z2-12) vs current packed-read matrix on 256 MiB sequential,
#                                checkpoint and site fixtures (strace open/pread counts when available), the
#                                run-window sweep and the 1M-candidate planner sanity
#   scripts/validate.sh vectors  golden client vectors (SigV4, presign, wire shapes) plus the
#                                fast GetBucketLocation/DeleteObjects/probe tests (seconds)
#   scripts/validate.sh client   Core Client Profile v1 (AWS SDK + minio-go [+ AWS CLI if
#                                installed]) against a managed server, plus physical-state invariance
#   scripts/validate.sh apps     browser-site and artifact/checkpoint application scenarios
#   scripts/validate.sh all      both
#   scripts/validate.sh fast     gofmt, vet, source/test maps and the root tests recorded as costing at most 1 s (T1 runner);
#                                refuses (exit 2) when more than 10% of the selection has no recorded cost
#   scripts/validate.sh root-qualify  the DF qualification of the root suite: every test, strict gate (exact skip policy
#                                z4/t1/skip-policy.tsv, baseline z4/t1/baseline-normal.tsv, flaky sequences), evidence in
#                                $Q_OUT (default $VALIDATE_LOG_DIR/root-qualify); resumable: rerun after an interruption
#   scripts/validate.sh qualify  the milestone multi-lane qualification (testing-harnesses/z4/t1/qualify.sh, hours)
#                                T1 stages: per-test results are reused only for the identical identity; T1_JOBS,
#                                T1_FRESH=1, T1_TIMEOUT (per-process timeout)
#   scripts/validate.sh STAGE... run named stages (see `list`)
#
# Every stage logs to $VALIDATE_LOG_DIR (default /tmp/zeros3-validate) and a
# failing stage prints the tail of its log. All requested stages run; the
# exit status is nonzero if any failed. A non-T1 stage that passed for the exact
# current tree (every tracked or unignored file), Go version and relevant
# environment is skipped on the next run (VALIDATE_FORCE=1 reruns it). T1 stages
# always run: t1run reuses per-test results only under their full identity.
# Harness sizes: REPACK_SIZE_MIB (default 1024 per profile), COMPACT_SIZE_MIB,
# COMPRESS_CLASS_MIB (per data family) and COMPRESS_SIZE_MIB (lifecycle store),
# PACK_SIZE_MIB, LOCATOR_SCALE (record counts for index-scale, default 5000000),
# HISTORY_SEG_MIB (history-life object half size, default 4), HISTORY_BASELINE_BIN
# (a build predating history pruning; default: built from the Z2-07 merge),
# BULK_SIZE_MIB (bulk-bench payload, default 256), BULK_BASELINE_BIN (a build
# without bulk transport to act as the v1 client; default: built from the
# Z2-06 commit), TIER_SEG_MIB (tier-life object segment size, default 4),
# TIER_BASELINE_BIN (the Z2-08 build, store formats 1-4; default: built from
# its merge commit 33478ce), CAS_SIZE_MIB (cas-bench PutObject size, default 256),
# CAS_MULTIPART_MIB (cas-bench multipart size, default 256), CAS_BASELINE_BIN (a build
# predating grouped CAS publication; default: built from the Z2-10 merge a2bf462),
# LOCALITY_BASELINE_BIN (the pre-locality build for locality-bench; default: built from the Z2-12
# merge 32c8d42), LOCALITY_SIZE_MIB (locality-bench object size, default 256),
# DIRECT_PACK_BASELINE_BIN (the pre-direct-pack build for direct-pack-bench; default: built from the
# Z2-14 merge 3df362b), DIRECT_PACK_SIZE_MIB / DIRECT_PACK_COMPRESS_MIB (object sizes, default 256 / 192).
set -u

# Ambient AWS_* settings would override the harnesses' fixed credentials.
for v in $(env | sed -n 's/^\(AWS_[A-Za-z0-9_]*\)=.*/\1/p'); do unset "$v"; done

root=$(CDPATH= cd -- "$(dirname -- "$0")/.." && pwd)
logs=${VALIDATE_LOG_DIR:-/tmp/zeros3-validate}
mkdir -p "$logs"
bin="$logs/zeros3-bin"

# The stage-cache key: the content of every tracked or unignored file (fixtures, cost and policy files included), the
# Go toolchain and every environment variable a stage or the tests can read. Without git, every file is hashed.
fingerprint() {
	{
		(cd "$root" && go version)
		env | grep -E '^(ZEROS3_|GO[A-Z0-9]*=|CGO_|T1_|Q_|[A-Z0-9_]*_(MIB|BIN|SCALE|SIZE)=)' | sort
		cd "$root" && if git rev-parse --git-dir >/dev/null 2>&1; then
			git ls-files -z -c -o --exclude-standard | sort -z | xargs -0 sha256sum 2>/dev/null
		else
			find . -type f -not -path './.git/*' -print0 | sort -z | xargs -0 sha256sum
		fi
	} | sha256sum | cut -d' ' -f1
}
fp=$(fingerprint)

build_bin() { (cd "$root" && CGO_ENABLED=0 go build -o "$bin" zeros3.go); }

stage_format()  { test -z "$(cd "$root" && gofmt -l . testing-harnesses)" || { (cd "$root" && gofmt -l . testing-harnesses); return 1; }; }
stage_modules() {
	cd "$root" && ! grep -q '^require\|^\s*require\s' go.mod && echo "root go.mod: no require directives" &&
		go vet ./... && (cd testing-harnesses && go vet ./...)
}
# Root tests run through the T1 runner: one test binary per source revision, isolated test processes under
# CPU/memory budgets, per-test results keyed by binary hash. Other packages keep plain go test.
t1() {
	mode=$1; shift
	(cd "$root/testing-harnesses" && go build -o "$logs/t1run" ./harness/t1run) || return 1
	(cd "$root" && "$logs/t1run" -mode "$mode" ${T1_JOBS:+-jobs $T1_JOBS} ${T1_FRESH:+-fresh} ${T1_TIMEOUT:+-test-timeout $T1_TIMEOUT} \
		-evidence "${T1_EVIDENCE:-$logs/t1-$mode.json}" "$@")
}
t1stages=" test fast authority authority-race race root-qualify "
stage_test()    { t1 normal -v; }
# The DF root-suite qualification: strict gate over every test of the binary, resumable, evidence kept in $Q_OUT.
stage_root-qualify() {
	out=$(realpath -m "${Q_OUT:-$logs/root-qualify}")
	mkdir -p "$out" || return 1
	base=${Q_BASELINE:-$root/testing-harnesses/z4/t1/baseline-normal.tsv}
	T1_EVIDENCE="$out/t1-normal.json" t1 normal -v -strict $([ -f "$base" ] && echo "-baseline $base") \
		-summary "$out/summary.tsv" ${Q_ACK:+-ack $Q_ACK} ${Q_UPDATE_COSTS:+-update-costs}
}
stage_fast()    {
	stage_format && (cd "$root" && go vet .) &&
		(cd "$root/testing-harnesses" && go run ./harness/toc_check -file ../zeros3.go && go run ./harness/toc_check -file ../zeros3_test.go) &&
		T1_EVIDENCE="${T1_EVIDENCE:-$logs/t1-fast.json}" t1 normal -fast 1
}
# Authority qualification: every root test outside the authority suite runs with all committed
# manifests retired onto delta bodies (ZEROS3_G1_RETIRE_ALL; tests of the CDC layout itself run with
# CDC authoritative and are covered by TestAuthorityEquiv_*); the authority suite runs natively.
# Both lanes always run, under the strict gate (exact skip policy, flake history), and keep their own evidence and
# per-test summary in $Q_OUT (default $VALIDATE_LOG_DIR/<stage>): <stage>.json/.tsv for the retired-everything lane,
# <stage>-native.json/.tsv for the authority suite. The stage fails if either lane fails.
authskip='^(TestAuthority|FuzzAuth|FuzzXDelta|TestXDelta)'
auth_lanes() {
	out=$(realpath -m "${Q_OUT:-$logs/$1}")
	mkdir -p "$out" || return 1
	rc=0
	T1_EVIDENCE="$out/$1.json" t1 "$1" -v -strict -skip "$authskip" -summary "$out/$1.tsv" ${Q_ACK:+-ack $Q_ACK} || rc=1
	T1_EVIDENCE="$out/$1-native.json" t1 "$2" -v -strict -run "$authskip" -summary "$out/$1-native.tsv" ${Q_ACK:+-ack $Q_ACK} || rc=1
	return $rc
}
stage_authority() { auth_lanes authority normal; }
stage_authority-race() { auth_lanes authority-race race; }
stage_static() {
	build_bin && cd "$root/testing-harnesses" && go run ./runner -group static -bin "$bin"
}
stage_s3() { build_bin && cd "$root/testing-harnesses" && go run ./runner -group s3 -bin "$bin"; }
stage_sync() { build_bin && cd "$root/testing-harnesses" && go run ./runner -group sync -bin "$bin"; }
stage_bulk() {
	cd "$root" && go test -count=1 -run 'TestBulk|TestSync_|TestReplicate_|TestRepair_|TestSnapshotRestore' .
}
stage_history() {
	cd "$root" && go test -count=1 -run 'TestPrune_|TestJournal_|TestVersions_|TestRestore_|TestCrash_JournalReplay|TestPack_StoreFormatVersionGate' .
}
# history-life and tier-life assert exact store-format level transitions (and that builds predating
# a level refuse the store), so they run with the explicit loose policy: the default small-object
# policy raises the level to 11 on the first small write (segment level: TestP1C_Format_*).
stage_history-life() {
	build_bin || return 1
	base="${HISTORY_BASELINE_BIN:-}"
	if [ -z "$base" ]; then
		base="$logs/zeros3-z2-07-baseline"
		tmp=$(mktemp -d) &&
			(cd "$root" && git archive 24ec2a6 zeros3.go go.mod | tar -x -C "$tmp") &&
			(cd "$tmp" && CGO_ENABLED=0 go build -o "$base" zeros3.go) || return 1
		rm -rf "$tmp"
	fi
	cd "$root/testing-harnesses" &&
		ZEROS3_SMALL_OBJECT_STORAGE=off ZEROS3_DIRECT_PACK_KIB=65536 ZEROS3_BIN="$bin" go run ./harness/z2_history_prune -seg-mib "${HISTORY_SEG_MIB:-4}" -baseline-bin "$base"
}
stage_bulk-bench() {
	build_bin || return 1
	base="${BULK_BASELINE_BIN:-}"
	if [ -z "$base" ]; then
		base="$logs/zeros3-v1-baseline"
		tmp=$(mktemp -d) &&
			(cd "$root" && git archive 0b3595c zeros3.go go.mod | tar -x -C "$tmp") &&
			(cd "$tmp" && CGO_ENABLED=0 go build -o "$base" zeros3.go) || return 1
		rm -rf "$tmp"
	fi
	cd "$root/testing-harnesses" &&
		go run ./harness/z2_bulk_transfer -bin "$bin" -baseline-bin "$base" -size-mib "${BULK_SIZE_MIB:-256}" \
			-delays-ms 0,5,10 -v1-workers 8 -v2-workers 8 -matrix-delay-ms 10
}
stage_cas-batch() { cd "$root" && go test -count=1 -run 'TestCASBatch_|TestBulkUpload_|TestRepair_' .; }
stage_cas-bench() {
	build_bin || return 1
	base="${CAS_BASELINE_BIN:-}"
	if [ -z "$base" ]; then
		base="$logs/zeros3-z2-10-baseline"
		tmp=$(mktemp -d) &&
			(cd "$root" && git archive a2bf462 zeros3.go go.mod | tar -x -C "$tmp") &&
			(cd "$tmp" && CGO_ENABLED=0 go build -o "$base" zeros3.go) || return 1
		rm -rf "$tmp"
	fi
	cd "$root/testing-harnesses" &&
		go run ./harness/z2_cas_batch -bin "$bin" -baseline-bin "$base" -size-mib "${CAS_SIZE_MIB:-256}" -multipart-mib "${CAS_MULTIPART_MIB:-256}" &&
		go run ./harness/z2_bulk_transfer -bin "$bin" -size-mib "${BULK_SIZE_MIB:-256}" -delays-ms 0,10 -v2-workers 8
}
stage_bundle() { cd "$root" && go test -count=1 -run 'TestBundle_|TestCASShardDirs_' .; }
stage_bundle-life() { cd "$root" && go test -count=1 -run 'TestBundleLife_' .; }
stage_bundle-scale() { cd "$root" && go test -count=1 -run 'TestBundleScale_' -v .; }
stage_bundle-delta() { cd "$root" && go test -count=1 -run 'TestBundleDelta_' .; }
stage_bundle-delta-life() { cd "$root" && go test -count=1 -run 'TestBundleDeltaLife_' -v .; }
stage_bundle-delta-scale() { cd "$root" && go test -count=1 -run 'TestBundleDeltaScale_' -v .; }
stage_locality() { cd "$root" && go test -count=1 -run 'TestLocality_|TestPackRun_' .; }
stage_locality-bench() {
	build_bin || return 1
	base="${LOCALITY_BASELINE_BIN:-}"
	if [ -z "$base" ]; then
		base="$logs/zeros3-z2-12-baseline"
		tmp=$(mktemp -d) &&
			(cd "$root" && git archive 32c8d42 zeros3.go go.mod | tar -x -C "$tmp") &&
			(cd "$tmp" && CGO_ENABLED=0 go build -o "$base" zeros3.go) || return 1
		rm -rf "$tmp"
	fi
	(cd "$root/testing-harnesses" &&
		ZEROS3_BIN="$bin" go run ./harness/z2_locality -baseline-bin "$base" -size-mib "${LOCALITY_SIZE_MIB:-256}" -pack-size-mib "${PACK_SIZE_MIB:-64}") &&
		cd "$root" && ZEROS3_LOCALITY_BENCH=1 go test -count=1 -run 'TestLocalityScale_|TestLocalityBench_' -v .
}
stage_direct-pack() { cd "$root" && go test -count=1 -run 'TestDirectPack_' .; }
stage_direct-pack-life() { cd "$root" && go test -count=1 -run 'TestDirectPackLife_' .; }
stage_direct-pack-bench() {
	build_bin || return 1
	base="${DIRECT_PACK_BASELINE_BIN:-}"
	if [ -z "$base" ]; then
		base="$logs/zeros3-z2-14-baseline"
		tmp=$(mktemp -d) &&
			(cd "$root" && git archive 3df362b zeros3.go go.mod | tar -x -C "$tmp") &&
			(cd "$tmp" && CGO_ENABLED=0 go build -o "$base" zeros3.go) || return 1
		rm -rf "$tmp"
	fi
	cd "$root/testing-harnesses" &&
		go run ./harness/z2_direct_pack -bin "$bin" -baseline-bin "$base" -size-mib "${DIRECT_PACK_SIZE_MIB:-256}" -compress-mib "${DIRECT_PACK_COMPRESS_MIB:-192}"
}
stage_tier() { cd "$root" && go test -count=1 -run 'TestTier_|TestLocator_' .; }
stage_tier-life() {
	build_bin || return 1
	base="${TIER_BASELINE_BIN:-}"
	if [ -z "$base" ]; then
		base="$logs/zeros3-z2-08-baseline"
		tmp=$(mktemp -d) &&
			(cd "$root" && git archive 33478ce zeros3.go go.mod | tar -x -C "$tmp") &&
			(cd "$tmp" && CGO_ENABLED=0 go build -o "$base" zeros3.go) || return 1
		rm -rf "$tmp"
	fi
	cd "$root/testing-harnesses" &&
		ZEROS3_SMALL_OBJECT_STORAGE=off ZEROS3_DIRECT_PACK_KIB=65536 ZEROS3_BIN="$bin" go run ./harness/z2_storage_tiers -seg-mib "${TIER_SEG_MIB:-4}" -baseline-bin "$base"
}
stage_tier-policy() { cd "$root" && go test -count=1 -run 'TestTierPolicy_' .; }
stage_tier-rebalance() {
	cd "$root" && go test -count=1 -run 'TestTierRebalance_' . && build_bin &&
		cd "$root/testing-harnesses" && ZEROS3_BIN="$bin" go run ./harness/z2_consumer -scenario rebalance
}
stage_vectors() {
	cd "$root" && go test -count=1 -run 'TestVectors_|TestGetBucketLocation|TestDeleteObjects_|TestProbe|TestListObjectsV2_' . &&
		{ ! command -v python3 >/dev/null || python3 testing-harnesses/vectors/gen.py --check; }
}
stage_client() { build_bin && cd "$root/testing-harnesses" && go run ./runner -group client -bin "$bin"; }
stage_apps() { build_bin && cd "$root/testing-harnesses" && go run ./runner -group apps -bin "$bin"; }
stage_repro() { cd "$root" && sh scripts/reproducible_build.sh; }

stage_race()    { t1 race -v; }
stage_crash()   { cd "$root" && go test -race -count=1 -run 'TestRepack_|TestPack_|TestPackCompress|TestTier_|TestTierRebalance_' .; }
stage_index() { cd "$root" && go test -count=1 -race -run 'TestLocator_' .; }
stage_index-scale() { cd "$root" && ZEROS3_LOCATOR_SCALE="${LOCATOR_SCALE:-5000000}" go test -count=1 -run 'TestLocatorScale' -v .; }
stage_repack() {
	build_bin && cd "$root/testing-harnesses" &&
		ZEROS3_BIN="$bin" go run ./harness/z2_repack -size-mib "${REPACK_SIZE_MIB:-1024}" -pack-size-mib "${PACK_SIZE_MIB:-32}"
}
stage_compact() {
	build_bin && cd "$root/testing-harnesses" &&
		ZEROS3_SMALL_OBJECT_STORAGE=off ZEROS3_DIRECT_PACK_KIB=65536 ZEROS3_BIN="$bin" go run ./harness/z2_packed_cas -size-mib "${COMPACT_SIZE_MIB:-1024}" -pack-size-mib "${PACK_SIZE_MIB:-32}"
}

stage_compression() {
	build_bin && cd "$root/testing-harnesses" &&
		ZEROS3_SMALL_OBJECT_STORAGE=off ZEROS3_DIRECT_PACK_KIB=65536 ZEROS3_BIN="$bin" go run ./harness/z2_pack_compression -class-mib "${COMPRESS_CLASS_MIB:-64}" -combined-mib "${COMPRESS_SIZE_MIB:-512}" -pack-size-mib "${PACK_SIZE_MIB:-32}"
}

normal="format modules test static s3 sync repro"
heavy="race crash repack compact compression index-scale bulk-bench cas-bench history-life tier-life"

case "${1:-normal}" in
list) echo "normal: $normal"; echo "heavy: $heavy"; echo "qualification: fast root-qualify qualify (milestone)"; echo "focused: index bulk cas-batch direct-pack direct-pack-life direct-pack-bench bundle bundle-life bundle-scale bundle-delta bundle-delta-life bundle-delta-scale locality locality-bench history history-life tier tier-policy tier-rebalance tier-life vectors client apps"; exit 0 ;;
normal) stages=$normal ;;
qualify) shift; exec bash "$root/testing-harnesses/z4/t1/qualify.sh" "${1:-$logs/qualify}" "${2:-$logs/qualify/scratch}" ;;
heavy) stages=$heavy ;;
all) stages="$normal $heavy" ;;
*) stages="$*" ;;
esac

failed=""
summary=""
for st in $stages; do
	if ! declare -F "stage_$st" >/dev/null; then
		echo "unknown stage: $st" >&2
		exit 2
	fi
	stamp="$logs/$st.ok"
	case "$t1stages" in *" $st "*) rm -f "$stamp" ;; esac
	if [ -z "${VALIDATE_FORCE:-}" ] && [ "$(cat "$stamp" 2>/dev/null)" = "$fp" ]; then
		echo "== $st: cached pass for current sources"
		summary="$summary\n  PASS(cached)  $st"
		continue
	fi
	echo "== $st: running (log $logs/$st.log)"
	start=$(date +%s)
	"stage_$st" >"$logs/$st.log" 2>&1
	rc=$?
	took=$(($(date +%s) - start))
	if [ $rc -eq 0 ]; then
		case "$t1stages" in *" $st "*) ;; *) echo "$fp" >"$stamp.tmp" && mv "$stamp.tmp" "$stamp" ;; esac
		echo "== $st: PASS (${took}s)"
		summary="$summary\n  PASS  ${took}s  $st"
	else
		rm -f "$stamp"
		echo "== $st: FAIL rc=$rc (${took}s) -- last lines of $logs/$st.log:"
		tail -n 40 "$logs/$st.log"
		failed="$failed $st"
		summary="$summary\n  FAIL  ${took}s  $st"
	fi
done
printf "== summary%b\n" "$summary"
if [ -n "$failed" ]; then
	echo "== FAILED stages:$failed"
	exit 1
fi
echo "== all requested stages passed"
