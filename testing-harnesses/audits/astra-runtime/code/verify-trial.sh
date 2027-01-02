#!/bin/bash
# Check a trial patch against staged source and any matching build stamp.
# Run from the repository root. With a second argument, export just those
# source and tests to an empty scratch directory for an overlay build.
set -euo pipefail
D=testing-harnesses/audits/astra-runtime
tmp=$(mktemp -d "${TMPDIR:?}/trial.XXXXXX")
export GIT_INDEX_FILE=$tmp/index
case "$1" in
 AW) patch=AW-burst; name=burst; stamp=aw; base=1f09035d205fbf82c294563907f3b42ce0f36b37 ;;
 AZ) patch=AZ-gather; name=vacant; stamp=az; base=1f09035d205fbf82c294563907f3b42ce0f36b37 ;;
 AXG) patch=AXG-demand; name=service; stamp=axg; base=1f09035d205fbf82c294563907f3b42ce0f36b37 ;;
 AXH) patch=AXH-terminal; name=service; stamp=axh; base=1f09035d205fbf82c294563907f3b42ce0f36b37 ;;
 BU) patch=BU-elastic; name=service; stamp=bu; base=1f09035d205fbf82c294563907f3b42ce0f36b37 ;;
 AU) patch=AU-decode; name=fan; stamp=au; base=1f09035d205fbf82c294563907f3b42ce0f36b37 ;;
 BA) patch=BA-live; name=live; stamp=ba; base=1f09035d205fbf82c294563907f3b42ce0f36b37 ;;
 BB) patch=BB-ramp; name=ramp; stamp=bb; base=1f09035d205fbf82c294563907f3b42ce0f36b37 ;;
 BC) patch=BC-stage; name=stage; stamp=bc; base=1f09035d205fbf82c294563907f3b42ce0f36b37 ;;
 BE) patch=BE-peers; name=peers; stamp=be; base=aea6bbec07c9381bc377d356b12130da1171dbae ;;
 BF) patch=BF-cohort; name=cohort; stamp=bf; base=aea6bbec07c9381bc377d356b12130da1171dbae ;;
 BH) patch=BH-wave; name=wave; stamp=bh; base=aea6bbec07c9381bc377d356b12130da1171dbae ;;
 BI) patch=BI-extents; name=extents; stamp=bi; base=aea6bbec07c9381bc377d356b12130da1171dbae ;;
 BJ) patch=BJ-inherit; name=inherit; stamp=bj; base=aea6bbec07c9381bc377d356b12130da1171dbae ;;
 BK) patch=BK-turnover; name=turnover; stamp=bk; base=aea6bbec07c9381bc377d356b12130da1171dbae ;;
 BL) patch=BL-borrow; name=borrow; stamp=bl; base=3ac0c7039ea26c86414dc9ec2d178d05bd3d3d12 ;;
 BN) patch=BN-cooperate; name=cooperate; stamp=bn; base=3ac0c7039ea26c86414dc9ec2d178d05bd3d3d12 ;;
 BP) patch=BP-rolling; name=rolling; stamp=bp; base=3ac0c7039ea26c86414dc9ec2d178d05bd3d3d12 ;;
 CF) patch=CF-subruns; name=pages; stamp=cf; base=139ec4132df81c21af61b1f83f5a6de0b28acf6f ;;
 CE) patch=CE-cursors; name=pages; stamp=ce; base=1ddf1df29e9c7c99a758d4eeb1e1abff4c94a6be ;;
 CD) patch=CD-pages; name=pages; stamp=cd; base=1ddf1df29e9c7c99a758d4eeb1e1abff4c94a6be ;;
 CB) patch=CB-trailing; name=trailing; stamp=cb; base=1ddf1df29e9c7c99a758d4eeb1e1abff4c94a6be ;;
 CC) patch=CC-tandem; name=tandem; stamp=cc; base=1ddf1df29e9c7c99a758d4eeb1e1abff4c94a6be ;;
 BY) patch=BY-serial-pages; name=pages; stamp=by; base=1ddf1df29e9c7c99a758d4eeb1e1abff4c94a6be ;;
 EY) patch=EY-reclaimable; name=islands; stamp=ey; base=d1b6c9643991fe4927231237a5fb3ec9f41933e3 ;;
 EX) patch=EX-rejoin; name=lead; stamp=ex; base=d1b6c9643991fe4927231237a5fb3ec9f41933e3 ;;
 EV) patch=EV-flightpages; name=pages; stamp=ev; base=d1b6c9643991fe4927231237a5fb3ec9f41933e3 ;;
 EU) patch=EU-loopbuf; name=lead; stamp=eu; base=d1b6c9643991fe4927231237a5fb3ec9f41933e3 ;;
 ES) patch=ES-duplex; name=duplex; stamp=es; base=f668c49236441474132e17cf0bc7d65d3a42db9d ;;
 ER) patch=ER-arrival; name=pages; stamp=er; base=d1b6c9643991fe4927231237a5fb3ec9f41933e3 ;;
 EP) patch=EP-lead; name=lead; stamp=ep; base=d1b6c9643991fe4927231237a5fb3ec9f41933e3 ;;
 EN) patch=EN-lag; name=pages; stamp=en; base=d1b6c9643991fe4927231237a5fb3ec9f41933e3 ;;
 EM) patch=EM-cohorts; name=pages; stamp=em; base=d1b6c9643991fe4927231237a5fb3ec9f41933e3 ;;
 EL) patch=EL-fullrun; name=pages; stamp=el; base=d1b6c9643991fe4927231237a5fb3ec9f41933e3 ;;
 EK) patch=EK-inline; name=islands; stamp=ek; base=d1b6c9643991fe4927231237a5fb3ec9f41933e3 ;;
 EJ) patch=EJ-witness; name=pages; stamp=ej; base=d1b6c9643991fe4927231237a5fb3ec9f41933e3 ;;
 EI) patch=EI-moves; name=moves; stamp=ei; base=d1b6c9643991fe4927231237a5fb3ec9f41933e3 ;;
 EG) patch=EG-detached; name=detached; stamp=eg; base=d1b6c9643991fe4927231237a5fb3ec9f41933e3 ;;
 EF) patch=EF-earned; name=earned; stamp=ef; base=d1b6c9643991fe4927231237a5fb3ec9f41933e3 ;;
 ED) patch=ED-islands; name=islands; stamp=ed; base=d1b6c9643991fe4927231237a5fb3ec9f41933e3 ;;
 EC) patch=EC-crossing; name=crossing; stamp=ec; base=d1b6c9643991fe4927231237a5fb3ec9f41933e3 ;;
 EA) patch=EA-regional; name=regional; stamp=ea; base=d1b6c9643991fe4927231237a5fb3ec9f41933e3 ;;
 DZ) patch=DZ-partner; name=partner; stamp=dz; base=d1b6c9643991fe4927231237a5fb3ec9f41933e3 ;;
 DX) patch=DX-bands; name=bands; stamp=dx; base=d1b6c9643991fe4927231237a5fb3ec9f41933e3 ;;
 DW) patch=DW-payback; name=repeat; stamp=dw; base=d1b6c9643991fe4927231237a5fb3ec9f41933e3 ;;
 DV) patch=DV-staticfit; name=staticfit; stamp=dv; base=d1b6c9643991fe4927231237a5fb3ec9f41933e3 ;;
 DU) patch=DU-routefirst; name=headroom; stamp=du; base=d1b6c9643991fe4927231237a5fb3ec9f41933e3 ;;
 DS) patch=DS-headroom; name=headroom; stamp=ds; base=d1b6c9643991fe4927231237a5fb3ec9f41933e3 ;;
 DR2) patch=DR2-pickup; name=pickup; stamp=dr2; base=d1b6c9643991fe4927231237a5fb3ec9f41933e3 ;;
 DR) patch=DR-pickup; name=pickup; stamp=dr; base=d1b6c9643991fe4927231237a5fb3ec9f41933e3 ;;
 DQ) patch=DQ-bridgework; name=pages; stamp=dq; base=d1b6c9643991fe4927231237a5fb3ec9f41933e3 ;;
 DP) patch=DP-horizon; name=horizon; stamp=dph; base=d1b6c9643991fe4927231237a5fb3ec9f41933e3 ;;
 DO) patch=DO-spans; name=demand; stamp=do; base=d1b6c9643991fe4927231237a5fb3ec9f41933e3 ;;
 DN) patch=DN-turninput; name=turninput; stamp=dn; base=d1b6c9643991fe4927231237a5fb3ec9f41933e3 ;;
 DL) patch=DL-align; name=demand; stamp=dl; base=d1b6c9643991fe4927231237a5fb3ec9f41933e3 ;;
 DM) patch=DM-rightsize; name=rightsize; stamp=dm; base=d1b6c9643991fe4927231237a5fb3ec9f41933e3 ;;
 DK) patch=DK-exchange; name=exchange; stamp=dk; base=d1b6c9643991fe4927231237a5fb3ec9f41933e3 ;;
 DD) patch=DD-lanes; name=repeat; stamp=dd; base=d1b6c9643991fe4927231237a5fb3ec9f41933e3 ;;
 DA) patch=DA-frontier; name=pages; stamp=da; base=d1b6c9643991fe4927231237a5fb3ec9f41933e3 ;;
 CZ) patch=CZ-momentum; name=demand; stamp=cz; base=d1b6c9643991fe4927231237a5fb3ec9f41933e3 ;;
 CY) patch=CY-converge; name=pages; stamp=cy; base=d1b6c9643991fe4927231237a5fb3ec9f41933e3 ;;
 CW) patch=CW-replay; name=repeat; stamp=cw; base=d1b6c9643991fe4927231237a5fb3ec9f41933e3 ;;
 CL2) patch=CL2-reconsider; name=demand; stamp=cl2; base=d1b6c9643991fe4927231237a5fb3ec9f41933e3 ;;
 CX) patch=CX-succession; name=pages; stamp=cx; base=d1b6c9643991fe4927231237a5fb3ec9f41933e3 ;;
 CT) patch=CT-merit; name=repeat; stamp=ct; base=d1b6c9643991fe4927231237a5fb3ec9f41933e3 ;;
 CP) patch=CP-chain; name=repeat; stamp=cp; base=d1b6c9643991fe4927231237a5fb3ec9f41933e3 ;;
 CL) patch=CL-reassess; name=demand; stamp=cl; base=d1b6c9643991fe4927231237a5fb3ec9f41933e3 ;;
 CK) patch=CK-readycopy; name=pages; stamp=ck; base=d1b6c9643991fe4927231237a5fb3ec9f41933e3 ;;
 CI) patch=CI-multiplex; name=repeat; stamp=ci; base=d1b6c9643991fe4927231237a5fb3ec9f41933e3 ;;
 CH) patch=CH-drain; name=demand; stamp=ch; base=139ec4132df81c21af61b1f83f5a6de0b28acf6f ;;
 CG) patch=CG-retained; name=repeat; stamp=cg; base=139ec4132df81c21af61b1f83f5a6de0b28acf6f ;;
 BZ) patch=BZ-prefix; name=repeat; stamp=bz; base=1ddf1df29e9c7c99a758d4eeb1e1abff4c94a6be ;;
 CA) patch=CA-front; name=fanout; stamp=ca; base=1ddf1df29e9c7c99a758d4eeb1e1abff4c94a6be ;;
 BX2) patch=BX2-ownership; name=fanout; stamp=bx2; base=1ddf1df29e9c7c99a758d4eeb1e1abff4c94a6be ;;
 BX) patch=BX-fanout; name=fanout; stamp=bx; base=1ddf1df29e9c7c99a758d4eeb1e1abff4c94a6be ;;
 BV) patch=BV-bounded; name=rolling; stamp=bv; base=1ddf1df29e9c7c99a758d4eeb1e1abff4c94a6be ;;
 BW) patch=BW-tiles; name=tiles; stamp=bw; base=1ddf1df29e9c7c99a758d4eeb1e1abff4c94a6be ;;
 BR) patch=BR-splice; name=splice; stamp=br; base=3ac0c7039ea26c86414dc9ec2d178d05bd3d3d12 ;;
 BS) patch=BS-relay; name=relay; stamp=bs; base=3ac0c7039ea26c86414dc9ec2d178d05bd3d3d12 ;;
 BS2) patch=BS2-relay; name=relay; stamp=bs2; base=3ac0c7039ea26c86414dc9ec2d178d05bd3d3d12 ;;
 DJ) patch=DJ-pledge; name=pledge; stamp=dj; base=3ac0c7039ea26c86414dc9ec2d178d05bd3d3d12 ;;
 DH) patch=DH-framefit; name=framefit; stamp=dh; base=3ac0c7039ea26c86414dc9ec2d178d05bd3d3d12 ;;
 DG) patch=DG-vintage; name=vintage; stamp=dg; base=3ac0c7039ea26c86414dc9ec2d178d05bd3d3d12 ;;
 DE) patch=DE-wire; name=wire; stamp=de; base=3ac0c7039ea26c86414dc9ec2d178d05bd3d3d12 ;;
 CS) patch=CS-cutover; name=cutover; stamp=cs; base=3ac0c7039ea26c86414dc9ec2d178d05bd3d3d12 ;;
 CQ) patch=CQ-forward; name=forward; stamp=cq; base=3ac0c7039ea26c86414dc9ec2d178d05bd3d3d12 ;;
 EW) patch=EW-frontview; name=inherit; stamp=ew; base=3ac0c7039ea26c86414dc9ec2d178d05bd3d3d12 ;;
 ET) patch=ET-transit; name=inherit; stamp=et; base=3ac0c7039ea26c86414dc9ec2d178d05bd3d3d12 ;;
 EQ) patch=EQ-frameview; name=inherit; stamp=eq; base=3ac0c7039ea26c86414dc9ec2d178d05bd3d3d12 ;;
 EO) patch=EO-liveframe; name=inherit; stamp=eo; base=3ac0c7039ea26c86414dc9ec2d178d05bd3d3d12 ;;
 EH) patch=EH-stagedloan; name=inherit; stamp=eh; base=3ac0c7039ea26c86414dc9ec2d178d05bd3d3d12 ;;
 EE) patch=EE-reclaim; name=inherit; stamp=ee; base=3ac0c7039ea26c86414dc9ec2d178d05bd3d3d12 ;;
 EB) patch=EB-price; name=inherit; stamp=eb; base=3ac0c7039ea26c86414dc9ec2d178d05bd3d3d12 ;;
 DY) patch=DY-borrowed; name=inherit; stamp=dy; base=3ac0c7039ea26c86414dc9ec2d178d05bd3d3d12 ;;
 DT) patch=DT-latefill; name=inherit; stamp=dt; base=3ac0c7039ea26c86414dc9ec2d178d05bd3d3d12 ;;
 DI) patch=DI-mosaic; name=inherit; stamp=di; base=3ac0c7039ea26c86414dc9ec2d178d05bd3d3d12 ;;
 DB) patch=DB-resident; name=inherit; stamp=db; base=3ac0c7039ea26c86414dc9ec2d178d05bd3d3d12 ;;
 CM) patch=CM-restart; name=restart; stamp=cm; base=3ac0c7039ea26c86414dc9ec2d178d05bd3d3d12 ;;
 BM) patch=BM-stripeout; name=stripeout; stamp=bm; base=3ac0c7039ea26c86414dc9ec2d178d05bd3d3d12 ;;
 W) patch=W-history; name=ghost; stamp=w; base=a01035700db418403e37bb943ac8881dd43ffffc ;;
 AS) patch=AS-unify; name=unify; stamp=as; base=87d7e2ad817131c98c979eddb7e35c546ece125f ;;
 AY) patch=AY-extents; name=tile; stamp=ay; base=87d7e2ad817131c98c979eddb7e35c546ece125f ;;
 AR) patch=AR-turn; name=turn; stamp=ar; base=1f09035d205fbf82c294563907f3b42ce0f36b37 ;;
 AT) patch=AT-attach; name=attach; stamp=at; base=1f09035d205fbf82c294563907f3b42ce0f36b37 ;;
 AQ) patch=AQ-directory; name=directory; stamp=aq; base=87d7e2ad817131c98c979eddb7e35c546ece125f ;;
 AN) patch=AN-fused; name=fused; stamp=an; base=87d7e2ad817131c98c979eddb7e35c546ece125f ;;
 AJd) patch=AJ-quota; name=quota; stamp=ajd; base=87d7e2ad817131c98c979eddb7e35c546ece125f ;;
 AJc) patch=AJ-quota; name=quota; stamp=ajc; base=87d7e2ad817131c98c979eddb7e35c546ece125f ;;
 AJ) patch=AJ-quota; name=quota; stamp=aj; base=87d7e2ad817131c98c979eddb7e35c546ece125f ;;
 AM) patch=AM-spare; name=verified; stamp=am; base=87d7e2ad817131c98c979eddb7e35c546ece125f ;;
 AL) patch=AL-output; name=output; stamp=al; base=87d7e2ad817131c98c979eddb7e35c546ece125f ;;
 AI) patch=AI-project; name=project; stamp=ai; base=73e29987af6d727304d3c2160adf7494971707c3 ;;
 AF) patch=AF-gaps; name=bridge; stamp=af; base=73e29987af6d727304d3c2160adf7494971707c3 ;;
 AH) patch=AH-interest; name=interest; stamp=ah; base=73e29987af6d727304d3c2160adf7494971707c3 ;;
 AE) patch=AE-runs; name=runshare; stamp=ae; base=73e29987af6d727304d3c2160adf7494971707c3 ;;
 AD) patch=../0020-credit; name=credit; stamp=ad; base=73e29987af6d727304d3c2160adf7494971707c3 ;;
 AA) patch=AA-serial; name=serialbatch; stamp=aa; base=a44cfbfad77c7741f902d969c16b5944b84092ab ;;
 R) patch=R-batch; name=response; stamp=r; base=a44cfbfad77c7741f902d969c16b5944b84092ab ;;
 *) exit 2 ;;
esac
git read-tree "$base"
if [[ $1 == CE ]];then
gzip -dc "$D/patches/alternatives/CD-pages.patch.gz" > "$tmp/pages"
grep -Fx "From: insightlabs38-pixel <insightlabs38@gmail.com>" "$tmp/pages"
git apply --cached --check "$tmp/pages"
git apply --cached "$tmp/pages"
[[ $(git rev-parse :zeros3.go) == f8138a5577bbcb985e9f02d3e21f7dec7901a80a ]]
[[ $(git rev-parse :zeros3_astra_pages_test.go) == 1db95ff859588fd03782fe038ce6b76a326d8202 ]]
fi
if [[ $1 == BX || $1 == BX2 || $1 == CA || $1 == BY || $1 == CC || $1 == CB ]];then
 gzip -dc "$D/patches/alternatives/BV-bounded.patch.gz" > "$tmp/bv"
 grep -Fx 'From: insightlabs38-pixel <insightlabs38@gmail.com>' "$tmp/bv"
 git apply --cached --check "$tmp/bv"
 git apply --cached "$tmp/bv"
 [[ $(git rev-parse :zeros3.go) == 637d3b428f847e19b96c8f32c3d70fa6de55dd51 ]]
fi
if [[ $1 == BX2 || $1 == CA ]];then
 gzip -dc "$D/patches/alternatives/BX-fanout.patch.gz" > "$tmp/bx"
 grep -Fx 'From: insightlabs38-pixel <insightlabs38@gmail.com>' "$tmp/bx"
 git apply --cached --check "$tmp/bx"
 git apply --cached "$tmp/bx"
fi
if [[ $1 == CA ]];then
gzip -dc "$D/patches/alternatives/BX2-ownership.patch.gz" > "$tmp/ownership"
grep -Fx "From: insightlabs38-pixel <insightlabs38@gmail.com>" "$tmp/ownership"
git apply --cached --check "$tmp/ownership"
git apply --cached "$tmp/ownership"
[[ $(git rev-parse :zeros3_astra_rolling_test.go) == 24963614e09873221081d40856cb47628c65b0f6 ]]
fi
gzip -dc "$D/patches/alternatives/$patch.patch.gz" > "$tmp/patch"
grep -Fx 'From: insightlabs38-pixel <insightlabs38@gmail.com>' "$tmp/patch"
git apply --cached --check "$tmp/patch"
git apply --cached "$tmp/patch"
if [[ $1 == AJc || $1 == AJd ]];then
 namepatch=AJc-compact
 if [[ $1 == AJd ]];then namepatch=AJd-live;fi
 gzip -dc "$D/patches/alternatives/$namepatch.patch.gz" > "$tmp/fixture"
 grep -Fx 'From: insightlabs38-pixel <insightlabs38@gmail.com>' "$tmp/fixture"
 git apply --cached --check "$tmp/fixture"
 git apply --cached "$tmp/fixture"
fi
file=zeros3_astra_${name}_test.go
files=(zeros3.go "$file")
if [[ $1 == BX || $1 == BX2 || $1 == CA || $1 == BY || $1 == CC || $1 == CB ]];then files+=(zeros3_astra_rolling_test.go);fi
if [[ $1 == AD ]];then files+=(zeros3_astra_buffers_test.go);fi
stampfile="$D/raw/$stamp-build.txt"
if [[ $1 == DR ]];then stampfile="$D/raw/drp-build.txt";fi
if [[ -e "$D/raw/$stamp-source.txt" ]];then
  if [[ -e $stampfile ]];then
    diff -u "$D/raw/$stamp-source.txt" <(head -"$(wc -l < "$D/raw/$stamp-source.txt")" "$stampfile")
  fi
  stampfile="$D/raw/$stamp-source.txt"
fi
diff -u <(head -"${#files[@]}" "$stampfile") <(for f in "${files[@]}";do git rev-parse ":$f";done)
git ls-files --stage "${files[@]}"
if [[ $# == 2 ]];then
  mkdir -p "$2"
  git checkout-index --prefix="$(realpath "$2")/" -- "${files[@]}"
fi
