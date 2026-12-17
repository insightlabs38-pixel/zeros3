# DF88: sync, replication and verification completion / repair

Pin research/next 3031590e (DF86+DF87 integrated); comparison baseline 1e8387833. Evidence in raw/, harnesses
in code/ (lab tests are .txt behind tags df88ab/df88lab; none join root discovery). Loopback fixtures only.

**1. Remote resource lifecycle (raw/s1-ab.txt, s1-race.txt).** Confirmed invariant violations, both
pre-existing (unchanged since DF23/DF55), not DF87 regressions. (a) startWindow added then refunded, so readers
saw remoteScanHeld at budget+window (pin: 181-255 samples over budget per run; candidate: 0). reserveBudget,
one CAS against the counter it bounds, now admits scan windows and prefetch read-ahead (30-150 ns). (b) close
released the disk cache under an admitted fill, whose put was then dropped (pin: warm restart refetched, 1 GET;
candidate: close waits ~100 ms for the fill, 0 GETs). remoteFills is now a lifetime fence: admission closes,
demand and background fills drain, and a 5 s grace cancels only background fills; demand fills admitted after
close run uncached. TestDF23DiskCacheRestart's "Gets:1" is a possible consequence only: a probe at shut saw no
fill in flight in 153 closes. Deterministic barrier tests (TestDF88Close*, ...ReserveBudgetLinearizable).

**2. Bounded directory sync (raw/s2-dirsync.txt).** Windows release their chunk lists, and the descriptors held
peak at three windows. Client peak RSS at 32768 files: pin 135/150 MiB (fresh/identical), candidate 40/31 MiB,
flat from 2048 files. With GOMEMLIMIT=48MiB the pin spends 27 CPU-s against the candidate's 17. A per-window
holder index replaces the files x chunks search (unique-heavy window 48 -> 3 ms). Lost batch replies are
resolved with the window's original precondition, so the pin's duplicate versions and overwrite of a concurrent
writer are gone; upload failures stop new batches but let in-flight ones finish, so accounting is exact (the
race run found the cancelled-but-arrived case).

**3. Research.** Commit path (raw/s3-commit.txt): measured floor. An identical rerun's commit CPU is MD5 ETag
36%, SHA-256 34% (chunk check plus object digest), reads 13%. Skipping the second SHA-256 for one-chunk objects
was within A/A noise and was reverted. Reusing old ETags is forbidden by the brief. Recursive authority
replication (raw/s3-replication.txt): each object's read-only prefix (descriptors, negotiate, export, spool)
runs up to 4 objects ahead while imports stay in listing order. 3.1-3.5x at 5-50 ms RTT, with identical
requests and bytes. No wire change, so legacy peers take the unchanged chunk path. A plan made stale by earlier
objects' chunks renegotiates and makes the sequential choice.

**4. DF87 (raw/s4-verify.txt, s4-scan-ab.txt).** Proof freshness held, but hooks fired before every read, so
mid-pass damage was untestable. Hooks now fire at each member's first read; TestDF88WholeDamageBetweenReads
fails on the pin. Plan state is per window of share-groups (2^18 references, identical plan). Body proofs are
admitted against one byte budget (cache memory at most pool + budget at any worker count) and use pooled read
buffers (phase allocation -30%). The "metadata" allocation was chunk payload: the deep chunk check now reads
into per-worker buffers, so 20k small objects verify in -26% CPU and -79% allocation, and an authority store in
-12% CPU. Not attempted: physically sorted remote issue and dependency-ordered bodies (IDEAS.md).

**Tests.** New tests are in zeros3_df88_test.go; no existing test, assertion or lane was changed. Targeted race
runs are clean (raw/*race*). Frozen engine 96896bd3 (zeros3.go blob 534f2779; source map 55/55, test map 40/40,
producer identity verified). Focused regression of 528 tests (raw/final-focus.txt): clean natively; under
retire-all the only failures are the 47 TestAuthority* tests, which run outside their lane and fail the same
way on the pin. Targeted race (raw/final-race.txt): clean. Single runs: `validate.sh fast` PASS (1958 pass,
292 skip, 0 fail); `validate.sh authority` PASS (strict: retire-all 2170 pass, 282 skip, 0 fail; native 109
pass, 11 skip, 0 fail) (raw/final-fast.txt, raw/final-authority.txt). Not run: authority-race, broad race, root.
