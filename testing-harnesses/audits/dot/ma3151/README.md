# MA3151 — local scrub-repair retries without a redundant stage

Exact DF95/96 owner, paired with the unchanged repair function. An actual
local repair still staged 2,182,016 bytes in both arms, restored every pack
byte, and reopened successfully. Each of three already-healthy retries
copied 2,182,016 bytes into a temporary file in stock and none in the
candidate. A separate damaged-record control outside the described
repair target still failed the whole proof in both; the candidate also
avoided staging that file.

Both native and race passed the paired local fixture and existing signed
repair, crash/publish, recode and scrub controls. This is transient staging
copy volume, not permanent disk capacity or latency. Remote stubs
continue to take the original eager-copy path. MA3160 separately
qualifies the clean signed remote control and portable patch before
recommending it.
