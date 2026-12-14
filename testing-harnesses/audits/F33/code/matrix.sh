#!/usr/bin/env bash
# matrix.sh SET FAMILY: the frozen scored matrix for one family. For each shape (TIER=1 tiered,
# TIER=0 untiered) and round k=1..3, three chains in rotated order:
#   inc  = incumbent binary (pin), incumbent commands
#   aa   = patched binary, incumbent commands (A/A: the patch must be inert when unused)
#   new  = patched binary, -base/-proof chain, proof-aware restore (24h), -sync-workers 8
# Tags: SET-FAMILY-t<TIER>-<arm>-r<k>. Nothing here is tuned after the freeze.
set -u
SET=$1 FAM=$2; C=$(dirname "$0")
case $FAM in dsrc) export PROBE=fmt/doc.go ;; hpy) export PROBE=json/__init__.py ;; *) echo "family?" >&2; exit 2 ;; esac
arms=(inc aa new)
for tier in 1 0; do
  for k in 1 2 3; do
    for i in 0 1 2; do a=${arms[$(( (i + k) % 3 ))]}
      tag=$SET-$FAM-t$tier-$a-r$k
      case $a in
        inc) ZBIN=/home/user/bin/zeros3-pin TIER=$tier bash $C/chain.sh $FAM inc $tag ;;
        aa)  ZBIN=/home/user/bin/zeros3-new TIER=$tier bash $C/chain.sh $FAM inc $tag ;;
        new) KEEP=$([ $k = 1 ] && echo 1 || echo 0) SW=8 PROOFAGE=24h ZBIN=/home/user/bin/zeros3-new TIER=$tier bash $C/chain.sh $FAM new $tag ;;
      esac >"$W/out/$tag.log" 2>&1
      echo "$(date -u +%T) $tag $(tr '\n' ' ' <$W/out/$tag/rc.txt 2>/dev/null)"
    done
  done
done
