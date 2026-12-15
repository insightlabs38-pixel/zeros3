# MA3660: bounded fallback for sparse selected-key sorting

The fixed stack plus adaptive cap (16 to 256 emitting keys)
removed MA3654's large dense allocation penalty: at 16,384
keys, adaptive dense kept 8.29 MB versus the controls' 8.27
MB, not the 9.85–9.98 MB unconditional cost. Dense elapsed
spread was large; no reliable CPU improvement. With 256
emitters adaptive sorted only those and used 64 KB vs 1.62 MB
and 0.40 ms vs 4.22–4.33 ms; all five beat both stocks.
At 512 keys, 17 emitters barely exceeded the threshold and
both guarded variants lost. Fixed-cap at 256 emitters was
slower than both stock medians. Don't generalize the cap.

Complete exact plans and actual 132-key dense fallback plus
steady no-op matched in ordinary and race, including durable
reopen. This tests owned decoded-row ordering, not the
persisted dense projection that regressed in MA3650.
