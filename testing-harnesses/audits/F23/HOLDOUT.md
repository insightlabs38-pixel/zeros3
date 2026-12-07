# F23 holdout (frozen before any holdout data was built)

Frozen at checkpoint commit "F23 active: checkpoint" carrying this file; the set below had never
been built, offloaded or measured when it was committed. Any later change is a new holdout and is
disclosed here.

## Inputs (families not used in development)
Development used Go 1.24.7/1.27.0 tool binaries and src tars, Python 3.12 sources and seed 2301.
Holdout set `holdout` (code/data/mkset.py, deterministic):
- lib/libavcodec.so.60.31.102  16,550,936 B  sha256 8231c9aecba7d02c132de0e16195ccb3e8002a235a5f364b3635df09e7f513e0
- lib/libx265.so.199           16,308,864 B  sha256 d36cd663a24eeca90178f95b91513b96ae1d4e3c6cf28557646af5926ef03934
- lib/libicudata.so.74.2       30,795,392 B  sha256 ddbb3718b8bd9cbd780e5ab08b4503c30a6c4fa0706ebe5d074ed6b596c1714e
- lib/libasan.so.8.0.0         10,924,208 B  sha256 8d5845bdf056b5db4cfb9fff40ad5eeea8f6da05a8ca6f5935a7d1c138ed2558
  (all from /usr/lib/x86_64-linux-gnu of this host image)
- perl/unicore.tar, perl/lib.tar: USTAR, mtime/uid/gid zeroed, of /usr/share/perl/5.38.2 (1,199 files,
  13,996,373 B; unicore 4,718,160 B)
- rand/h0, rand/h1: 6 MiB each, Python random.Random(2399).randbytes
Built objects' SHA-256 are recorded in raw/holdout/manifest.jsonl when built.

## Store and placement
code/setup_store.sh with ENC=lzrc (tier policy cold + rebalance -offload=false, LZRC records), offload
-bundle-below 1 MiB through the proxy with the network unshaped, DF38 manage -init and release-hold;
snapshots store.cold/backend.cold and store.offloaded/backend.offloaded taken as in development.

## Variants (one pin: DF48 3ab035dd)
- INC: incumbent, /home/user/bin/zeros3 sha256 0cda61a3617bc55ebc99023bbb3b8031dc033ddf84fe250e783986819486b3b0
  (zeros3.go 2c18b77d...).
- CAND: P1 (scan windows 8 MiB, forward header stream) + P2 (deep lookahead prefetch) + P3 with
  remoteOffloadAhead=1, /home/user/bin/zeros3-f23p3a1 sha256 153b87fac81602797a4dfc58999413526f164a341fcd3bd2b6340490565be9ec
  (patched zeros3.go 02cf0058... with the one-line P3 default 1: 05539830...). P3 ships default-off.
- INC2: INC again, A/A for lanes whose development effect was under 3x (offload, tiermove, scrub,
  verifydeep, backup, foreground).

## Network regimes (netproxy, shared aggregate link, both directions)
- r80: 80 ms RTT, 100/100 Mbit, no jitter: 3 repetitions, variant order rotated per repetition
  (rep1 INC,CAND,INC2; rep2 CAND,INC2,INC; rep3 INC2,INC,CAND).
- r20: 20 ms, 1000/1000 Mbit; rj: 40 ms RTT, 10 ms jitter, 200/200 Mbit: 1 repetition, INC and CAND.
- rf (faults, 80 ms/100 Mbit): GET every 9th answered 429, plus one truncated GET and one 500: recall,
  verifydeep, offload for INC and CAND, 1 repetition.

## Lanes
offload (from store.cold), recall, tiermove (cold->warm), scrub, verifydeep, backup create (owner
takeover) then restore -mode local, foreground cold sparse (100 x 4 KiB, conc 1) and cold whole
(one GET per object) through `zeros3 serve`. Each lane starts from the snapshot pair.

## Metrics and acceptance (decided before the data)
Exactness gate (any failure rejects CAND): every recalled/restored/moved object and every foreground
read byte- and SHA-256-exact against the manifest (loadgen or engine read-back), verify -deep clean
after each lifecycle lane, fault regime either exact or failed closed (stubs intact, no published
partial state, rerun converges).
Acceptance of a lane gain: median wall at r80 improves by >= 1.5x for recall, restore and verifydeep;
no lane's CAND median at r80 is worse than INC's by more than 10% or the A/A spread, whichever is larger;
remote bytes moved per lane within 1.10x of INC (verifydeep header pass expected <= 1.10x);
CAND peak RSS <= INC + 72 MiB (two 8 MiB windows per scan worker, four workers, plus margin).
Reported per lane: wall median and range, requests, request bytes, response bytes, connections, max
in-flight, peak RSS; foreground p50/p95/p99. Hindsight floors are labelled models.
