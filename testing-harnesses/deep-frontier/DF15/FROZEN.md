# DF15 frozen confirmation protocol

Frozen before any held-out measurement. The seven confirmation families
in `fixtures.tsv` were fetched and hashed only.

## Selected architecture

Native XD envelopes whose frames close at a program budget
(`AuthPolicy.FrameProgram`, 64 KiB, span cap 4 MiB) instead of the
default 128 KiB target span. Frames remain independent DEFLATE streams,
so the format, reader and proof are unchanged. Development evidence:
exact frame DP on MDN and M4 tar, and native MDN −4.3% visible.

## Lanes, in this order (reversed on the second acquisition)

`cdc`, `delta`, `delta-span512`, `delta-program64`, `mixed`,
`mixed-program64`, `merge256`. `delta` is the DF12 native delta policy.
`delta-span512` is the existing span knob, a control for "larger frames"
without the program rule. `merge256` joins native CDC chunks up to the
256 KiB pack record limit and stores them as concat leaves: the
compression-aware coarse segmentation ceiling. `coarse18` was dropped
after development showed records above 256 KiB stay raw.

## Families and order

`emoji-json`, `grep-tar`, `sqlite-so`, `emoji-db`, `rfc-docs`,
`pythia-ckpt`, `grep-xz`. Objects in registered order. Acquisition A
fetches into a new directory; acquisition B fetches again into another
and runs families and lanes in reverse.

## Measurements

Complete allocated bytes at visible, snapshot and pruned states; pack
bytes; optimizer CPU, IO and heap; peak heap; signed whole, 4 KiB and
64 KiB reads with cold isolation and read tracing. GOMAXPROCS=2, no
other DF15 jobs running.

## Decision rule

Keep `FrameProgram` as an opt-in capability if `delta-program64` lowers
visible allocation against `delta` by at least 2% on at least two
families, is no more than 1% worse on any family, and keeps the warm
signed 4 KiB median within 2× of `delta`. The default framing is not
changed by DF15 in any case. Report every family, including losses.
