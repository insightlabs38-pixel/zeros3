# ZeroS3 Dot research state

- LR29 active, owner 95dde998af2c38ca424919fb64b4f686, heartbeat 2026-12-05T02:20:18Z, lease until 2026-12-05T03:05:18Z. Closed DF38 remains the immutable experimental pin.
- Passed read-side exact 801 + 144 fixture checks per variant. Request-scoped skip and span-bounded dense ring are the current candidate; sparse and 24-bit alternatives remain evidence, not default changes.
- Next: real packed-construction pricing and signed/native race qualification, then MA41 at repZSappendUv. See LR29/ACTIVE.md.
