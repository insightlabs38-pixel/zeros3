# DF88 state

- Owner token: df88-7776f6ca71b9
- Role: DF88 owner (sync, replication and verification completion / repair). Sole publisher.
- Pin: research/next 3031590e6ffd3abd6a4be234fd4e12ca5f10003f (DF86_COMPLETE DF87_COMPLETE DF86_DF87_INTEGRATED; engine tree b51a46e77). Comparison baseline: 1e8387833974f850320e4300b07b1a7cdcfc0d91.
- Lease: active, expires 2026-12-13T06:30Z (UTC).
- Status: active. Sections 1-2 repaired (raw/s1-ab.txt, raw/s2-dirsync.txt). Section 3: commit path measured floor (raw/s3-commit.txt); pipelined recursive authority replication, 3.1-3.5x at 5-50 ms RTT (raw/s3-replication.txt). Section 4: hooks at first read, windowed whole-pass plans, body-proof byte budget and pooled buffers (raw/s4-verify.txt).
- Frozen candidate: 96896bd3 (zeros3.go blob 534f2779; source map and producer source verified).
- Done on the frozen engine: focused regression (raw/final-focus.txt: native clean; retire-all = pin's 47 out-of-lane TestAuthority*), targeted race (raw/final-race.txt, clean), validate.sh fast PASS (raw/final-fast.txt: 1958 pass, 292 skip, 0 fail).
- Remaining: validate.sh authority (single run, in progress); publish.
