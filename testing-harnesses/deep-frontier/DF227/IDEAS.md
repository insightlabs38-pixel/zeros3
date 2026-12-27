# DF227 ideas (beyond the mission)

- Operation IDs that expire with a declared window (by offset or by time) instead of for ever: 11.7 of 14.4 MB of the lab's state are IDs. Needs a rule
  for what a resend after the window means, which a producer would have to promise.
- Shards that split by key range when they grow, so that a suffix of few keys rewrites few bytes; today a suffix spread over all keys rewrites all 256.
