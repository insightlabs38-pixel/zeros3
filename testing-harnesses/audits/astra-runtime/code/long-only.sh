#!/bin/bash
# Produce a standalone diff against the original pin on stdout.
# For independent units skip prior source map edits. Rebuild it in scratch.
set -euo pipefail
pin=f668c49236441474132e17cf0bc7d65d3a42db9d
case ${1:-cache} in
 credit)
   patches=(0005-reuse-reconstruction 0006-fit-output 0007-charge-loans 0010-scratch-lifetime 0020-credit)
   testfile=zeros3_astra_credit_test.go
   rev=82cb097564a6f91542061508fa614a2835b8d0f1
   map=-145,21
   region='/^func authLongIdle(/,/^func (x \*authLong) readAt(/p; /^func (x \*authLong) produce(/,/^func (s \*Store) authOpenReader(/p; /^func (s \*Store) authOpenServedFor(/,/^}/p; /^\s*\"weak\"/p'
   ;;
 extents)
   patches=(0003-long-trial 0012-interior 0015-edges 0026-extents)
   testfile=zeros3_astra_inherit_test.go
   rev=3ac0c7039ea26c86414dc9ec2d178d05bd3d3d12
   map=-146,21
   region='/^const servedPart =/,/^type authLong struct {/p; /^.*output \*servedOutput$/p; /^\s*var collect bool$/,/^\s*ei := u.ext /p; /r.x.output|rd.x.output/p; /^type winCache struct {/,/^}/p; /^func winShardOf(/,/^func (c \*winCache) shard(/p; /^type spanCursor struct {/,/^\/\/ An opt-in authority representation/p'
   ;;
 directory)
   patches=(0024-directory)
   testfile=zeros3_astra_attach_test.go
   rev=aea6bbec07c9381bc377d356b12130da1171dbae
   map=-146,21
   region='/^type xdDirectory struct {/,/^type authDeltaBody struct {/p; /^func (c \*authCtx) newDelta(/,/^}/p; /^type xdProgCache struct {/,/^}/p; /^func (c \*xdProgCache) purge(/,/^}/p; /^func (c \*xdProgCache) dropTagged(/,/^}/p; /^\s*"weak"/p'
   ;;
 splice)
   patches=(0005-reuse-reconstruction 0006-fit-output 0007-charge-loans 0010-scratch-lifetime 0022-destinations 0028-splice)
   testfile=zeros3_astra_splice_test.go
   rev=1ddf1df29e9c7c99a758d4eeb1e1abff4c94a6be
   map=-145,21
   region='/^func (x \*authLong) readAt(/,/^}/p; /^func (x \*authLong) scatter(/,/^func (x \*authLong) checkFrames(/p'
   ;;
 routed)
   patches=(0005-reuse-reconstruction 0006-fit-output 0007-charge-loans 0010-scratch-lifetime 0022-destinations)
   testfile=zeros3_astra_project_test.go
   rev=1f09035d205fbf82c294563907f3b42ce0f36b37
   map=-145,21
   region='/^func (x \*authLong) readAt(/,/^}/p; /^func (x \*authLong) scatter(/,/^func (x \*authLong) checkFrames(/p'
   ;;
 subruns)
   patches=(0001-ordered-workers 0002-local-prefix 0008-serial-window 0014-byte-window 0021-flights 0030-pages 0032-subruns)
   testfile=zeros3_astra_pages_test.go
   rev=d1b6c9643991fe4927231237a5fb3ec9f41933e3
   map=-104,63
   region='/^type packTrace struct {/,/^}/p; /serialRuns .*serialSlot/p; /rangeRuns .*serialSlot/p; /^type packRunReader struct {/,/^\/\/ nativeColdRecords makes/p; /runFlights .*packRunFlight/p; /runInterest .*atomic.Int32/p; /^type pipeTask struct {/,/^func (p \*pipeReader) close()/p; /^type manifestReader struct {/,/^func (m \*manifestReader) fetchRun(/p; /^func (m \*manifestReader) fetchRun(/,/^}/p'
   ;;
 pages)
   patches=(0001-ordered-workers 0002-local-prefix 0008-serial-window 0014-byte-window 0021-flights 0030-pages)
   testfile=zeros3_astra_pages_test.go
   rev=139ec4132df81c21af61b1f83f5a6de0b28acf6f
   map=-104,63
   region='/^type packTrace struct {/,/^}/p; /serialRuns .*serialSlot/p; /^type packRunReader struct {/,/^\/\/ nativeColdRecords makes/p; /runFlights .*packRunFlight/p; /runInterest .*atomic.Int32/p; /^type pipeTask struct {/,/^func (p \*pipeReader) close()/p; /^type manifestReader struct {/,/^func (m \*manifestReader) fetchRun(/p; /^func (m \*manifestReader) fetchRun(/,/^}/p'
   ;;
 flights)
   patches=(0001-ordered-workers 0002-local-prefix 0008-serial-window 0014-byte-window 0021-flights)
   testfile=zeros3_astra_interest_test.go
   rev=87d7e2ad817131c98c979eddb7e35c546ece125f
   map=-104,63
   region='/^type packRunReader struct {/,/^\/\/ nativeColdRecords makes/p; /runFlights .*packRunFlight/p; /runInterest .*atomic.Int32/p; /^type pipeTask struct {/,/^func (p \*pipeReader) close()/p; /^type manifestReader struct {/,/^func (m \*manifestReader) fetchRun(/p; /^func (m \*manifestReader) fetchRun(/,/^}/p'
   ;;
 pieces)
   patches=(0017-frame-run 0018-pieces)
   testfile=zeros3_astra_direct_test.go
   rev=73e29987af6d727304d3c2160adf7494971707c3
   map=-146,21
   region='/^type authFrameRun struct {/,/^func (x \*authLong) fillDelta(/p; /^func (x \*authLong) fillDelta(/,/^}/p'
   ;;
 frame-run)
   patches=(0017-frame-run)
   testfile=zeros3_astra_run_test.go
   rev=a01035700db418403e37bb943ac8881dd43ffffc
   map=-146,21
   region='/^type authFrameRun struct {/,/^func (x \*authLong) fillDelta(/p; /^func (x \*authLong) fillDelta(/,/^}/p'
   ;;
 literal)
   patches=(0016-literal)
   testfile=zeros3_astra_literal_test.go
   rev=a44cfbfad77c7741f902d969c16b5944b84092ab
   map=-146,21
   region='/^func (x \*authLong) literal(/,/^func (x \*authLong) scatter(/p'
   ;;
 edges)
   patches=(0003-long-trial 0012-interior 0015-edges)
   testfile=zeros3_astra_edge_test.go
   rev=6bbd0c7b57c6077da3a5495b9d33e57407076a95
   map=-153,14
   region='/^func (s \*Store) openServedReaderFor(/,/^}/p; /^func longKey(/,/^\/\/ An opt-in authority representation/p'
   ;;
 budget)
   patches=(0001-ordered-workers 0002-local-prefix 0008-serial-window 0014-byte-window)
   testfile=zeros3_astra_budget_test.go
   rev=094e20cfa9b617fdb9e4d0398c4d4b8a24853f46
   map=-132,35
   region='/^type pipeTask struct {/,/^func (p \*pipeReader) close()/p; /^type manifestReader struct {/,/^func (m \*manifestReader) fetchRun(/p; /^func (m \*manifestReader) fetchRun(/,/^}/p'
   ;;
 interior)
   patches=(0003-long-trial 0012-interior)
   testfile=zeros3_astra_interior_test.go
   rev=334fe00c06c343b6cec6a056e3719b3a31d249af
   map=-145,22
   region='/^func (s \*Store) openServedReaderFor(/,/^}/p; /^func longKey(/,/^func (r \*longHit) close()/p'
   ;;
 inflate)
   patches=(0011-inflate)
   testfile=zeros3_astra_inflate_test.go
   rev=38fc2d1ec59dc97d636b013ee1fda53aaf3dee07
   map=-146,21
   region='/^func xdLowerFrame(/,/^}/p'
   ;;
 frames)
   patches=(0009-frame-tables)
   testfile=zeros3_astra_frames_test.go
   rev=c64ad8fded1ae918ae621664f61bb294e223763c
   map=-145,21
   region='/^func xdParseHeader(/,/^}/p'
   ;;
 serial)
   patches=(0008-serial-window)
   testfile=zeros3_astra_serial_test.go
   rev=bf76180256517d8539d666672e6a37e0b36e8dad
   map=-103,63
   region='/^type packRunWindow struct {/,/^\/\/ nativeColdRecords makes/p; /^type manifestReader struct {/,/^func (m \*manifestReader) fetchRun(/p; /^func (m \*manifestReader) fetchRun(/,/^}/p'
   ;;
 cache)
   patches=(0003-long-trial)
   testfile=zeros3_astra_long_test.go
   rev=813462c5acc50cb309bf7b189c9ed2a19d4a4713
   map=-152,14
   region='/^func longKey(/,/^func (r \*longHit) close()/p'
   ;;
 reuse|fit|loans|lifetime)
   patches=(0005-reuse-reconstruction)
   testfile=zeros3_astra_buffers_test.go
   rev=097ed91064ca2b9af724e43486af856294fbcdd3
   if [[ $1 == fit || $1 == loans || $1 == lifetime ]]; then
     patches+=(0006-fit-output)
     rev=a55d799778eba29b7ad9eeb25ac5adffa420f05c
   fi
   if [[ $1 == loans || $1 == lifetime ]]; then
     patches+=(0007-charge-loans)
     rev=2438b2b8b40ffafbb48aacfe532617f24236b640
   fi
   if [[ $1 == lifetime ]]; then
     patches+=(0010-scratch-lifetime)
     rev=82bb400034d68a648392ad3c4314ecf6c7f2c9c3
   fi
   map=-145,21
   region='/^func authLongIdle(/,/^func (s \*Store) authOpenReader(/p'
   ;;
 *) exit 2 ;;
esac
base=$PWD
scratch=$(mktemp -d "${TMPDIR:?}/long-only.XXXXXX")
export GIT_DIR=$(git rev-parse --absolute-git-dir)
export GIT_WORK_TREE=$scratch GIT_INDEX_FILE=$scratch/index
cd "$scratch"
git read-tree "$pin"
for patch in "${patches[@]}"; do
  gzip -dc "$base/testing-harnesses/audits/astra-runtime/patches/$patch.patch.gz" > full.patch
  grep -Fx 'From: insightlabs38-pixel <insightlabs38@gmail.com>' full.patch >&2
  omit=$map
  case "$patch" in
    0001-*|0002-*) omit=-131,35 ;;
    0015-*) omit=-153,14 ;;
    0012-*) omit=-145,22 ;;
    *-splice) omit=-146,21 ;;
    0022-*) omit=-146,21 ;;
    0020-*) omit=-146,21 ;;
    0014-*) omit=-132,35 ;;
    0008-*) omit=-103,63 ;;
    *-subruns) omit=-109,58 ;;
  esac
  if [[ "$patch" == 0003-long-trial ]]; then omit=-152,14; fi
  if [[ "$patch" == 0010-scratch-lifetime ]]; then omit=-95,70; fi
  awk -v map="$omit" '/^@@ / {omit=($2==map)} !omit {print}' full.patch > body.patch
  if [[ $patch == 0026-extents ]];then
    # The original reader does not have the optional scratch bank.
    # Remove only its struct field and adapt the two context lines.
    sed -e '/^[-+]\s*pool\s*\*authScratch /d' -e '/^ \s*pool := r.x.pool$/d' \
        -e 's/top: body, pool: authLongBufs.acquire()/top: body/' body.patch > inherit.patch
    git apply --cached --recount inherit.patch
  else
    git apply --cached body.patch
  fi
done
if [[ ${1:-cache} == directory ]];then
 git checkout-index -- zeros3.go
 sed -i '/^\s*"uuid"$/a\	"weak"' zeros3.go
 grep -Fx '	"weak"' zeros3.go >&2
 git add -- zeros3.go
fi
tests=("$testfile")
if [[ ${1:-cache} == pages || ${1:-cache} == subruns ]]; then tests+=(zeros3_astra_test.go zeros3_astra_serial_test.go zeros3_astra_budget_test.go zeros3_astra_interest_test.go); fi
if [[ ${1:-cache} == splice ]]; then tests+=(zeros3_astra_buffers_test.go zeros3_astra_project_test.go); fi
if [[ ${1:-cache} == extents ]]; then tests+=(zeros3_astra_long_test.go zeros3_astra_interior_test.go zeros3_astra_edge_test.go); fi
if [[ ${1:-cache} == routed ]]; then tests+=(zeros3_astra_buffers_test.go); fi
if [[ ${1:-cache} == flights ]]; then tests+=(zeros3_astra_test.go zeros3_astra_serial_test.go zeros3_astra_budget_test.go); fi
if [[ ${1:-cache} == credit ]]; then tests+=(zeros3_astra_buffers_test.go); fi
if [[ ${1:-cache} == pieces ]]; then tests+=(zeros3_astra_run_test.go); fi
if [[ ${1:-cache} == budget ]]; then tests+=(zeros3_astra_test.go zeros3_astra_serial_test.go); fi
if [[ ${1:-cache} == edges ]]; then tests+=(zeros3_astra_long_test.go zeros3_astra_interior_test.go); fi
if [[ ${1:-cache} == interior ]]; then tests+=(zeros3_astra_long_test.go); fi
git checkout-index -f -- zeros3.go "${tests[@]}"
python3 "$base/testing-harnesses/z4/c1/srcmap.py" zeros3.go
git add -- zeros3.go
[[ $(git rev-parse :$testfile) == $(git rev-parse "$rev:$testfile") ]]
git show "$rev:zeros3.go" > combined
for file in combined zeros3.go; do
 sed -n "$region" "$file" > "$file.body"
 if [[ ${1:-cache} == lifetime ]]; then
    sed -n '/^func (s \*Store) authOpenServedFor(/,/^}/p' "$file" >> "$file.body"
    grep -Fx '	"weak"' "$file" >> "$file.body"
 fi
done
test -s combined.body
cmp combined.body zeros3.go.body
git diff --cached --check "$pin"
git diff --cached --full-index "$pin" -- zeros3.go "${tests[@]}" > change
git read-tree "$pin"
git apply --cached --check change
git apply --cached change
git ls-files --stage zeros3.go "${tests[@]}" >&2
cat change
