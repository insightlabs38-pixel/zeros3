# MA3226: Distinguish durable expiry from the reported count

J1 has an acknowledgment watermark separate from the journal bytes.
In two injected failures, 16 already-synced abort frames replayed
exactly and eight candidates remained. When the watermark write
failed but removal worked, the first group returned count 16.
When both failed, the operation returned count zero even though
the same 16 records replayed. A poisoned writer would not accept
a later mutation. No acknowledged young session was lost.

J2 has sealed group framing and no separate J1 watermark. Captured
a disposable store after sync but before updating the in-memory
list: 24 old uploads still showed in that process, the copied store
reopened with the exact eight remaining, and the same-key young
session stayed visible. No attempt to retrofit a J1 watermark to J2.

Focus and race confirm all three cases without a new journal format.
Together with MA3229's cut replay, this supports testing the J2-only
clean variant. It is not an all-device power-loss claim.
