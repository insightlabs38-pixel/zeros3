#!/bin/sh
# F20 X1 retrospective: build each DF close release's CLI with one research line added after the plan cache's
# executable fingerprint: ZEROS3_F20_FIXEXE=1 replaces it with zeros, so two releases' keys agree whenever their
# cache version, policy JSON and inputs agree. Builds go to /home/user/f20/bin-retro/<name>; the worktree is
# disposable and the line is never committed.
set -e
W=/home/user/wt/retro; B=/home/user/f20/bin-retro; mkdir -p $B
[ -d $W ] || git -C /home/user/zeros3 worktree add -q --detach $W a87a40f2
while read name sha; do
  [ -x $B/$name ] && continue
  git -C $W checkout -q -f --detach $sha
  n=$(grep -c '^	exe, err := rgExecSum()$' $W/zeros3.go)
  [ "$n" = 1 ] || { echo "$name: fingerprint line count $n"; exit 1; }
  sed -i 's/^	exe, err := rgExecSum()$/	exe, err := rgExecSum(); if os.Getenv("ZEROS3_F20_FIXEXE") == "1" { exe = [32]byte{} }/' $W/zeros3.go
  (cd $W && nice -n 10 go build -o $B/$name .)
  git -C $W checkout -q -- zeros3.go
  echo "$name $sha $(sha256sum $B/$name | cut -c1-16)"
done <<LIST
df24 0b01148e
df25 fc57cd2e
df26 6e249661
df27 e8e86c5b
df28 ffe3aa37
df29 89cf2f4a
df30 3e947b13
df31 48f26a38
df32 195bb29b
df33 9fc38504
df34 1f2444e2
df35 fc57e7b7
df36 690c2642
df37 c5cf6693
df38 7a97e801
df39 a87a40f2
LIST
