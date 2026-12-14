# MA3217: Qualified one-stamp DF95/96 portfolio

Owner e2a62797, original engine f116e8fe; final producer-stamped
engine 817ce254c6ddde69dec0f55a3f1030a25a87bd7d.
Use this portfolio **instead of** stacking MA3203, MA3209 and
MA3211's separately stamped files. MA3157 is a separate portfolio,
not compositional by assertion.

- MA3203: compact checked snapshot key/ID, no extra canonical copy
  for digest-only reads, exact paged reproof sharing, warm plan
  cache inflater reuse without producer/writer behavior changes.
- MA3209: Copy/Restore validate the exact root length and closure
  without whole-store inventory; global Verify/GC unchanged.
- MA3211: bounded multipart part selection and exact compound-cursor
  filtering. No first-page heap or persistent roster index.

Normal and race each passed 33 top-level groups, including both
layouts' wrong-root-length refusal, global authority failures,
live signed snapshot and multipart cases, original producer/golden
assertions and focused fuzz seeds. Both CGO-free Linux builds passed.
Forward and inverse re-applied exactly. Independent effect sizes are
in the component receipts. Packed-cache/roster/pin/expiry prototypes
are not in this patch.
