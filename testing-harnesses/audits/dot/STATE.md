# ZeroS3 Dot research state

- Status: ACTIVE LR20, verified response-buffer ownership, backpressure and handoff.
- Opened 2026-12-04T11:58:03+00:00; lease expires 2026-12-04T12:43:03+00:00. Last closed MA30 1a1a082ce2d3935222e3c0b30e526afe137a7310.
- DF33 qualifying source 0905867a182544959692acbef8fc6bce9179aab8. Initial experimental incumbent is the byte-exact MA29 + LR19 + selective-MA30 stack, engine SHA-256 7d4e9b8e6ec5ee4d4061332316ddb9874d5e6621bda37c14d59b7696ddd26842.
- Compare actual stream piece allocation with expected range-sized buffers, bounded opt-in recycle and short acknowledgment handoff controls without weakening verification, first-byte fallback, content lifetime or cancellation. Do not treat NVM/NIC hardware results as portable.
- Publish only to audit/dot through the established connector identity.
