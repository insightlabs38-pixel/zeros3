# MA3229: Exact expiry replay across pre-ack byte cuts

A real group of 16 existing abort frames was captured after write
and before sync/ack from a disposable store. On separate copies
of that exact state, shortened the journal and reopened as owner.
All previously acknowledged young and other-prefix sessions were
preserved. Each replayed abort matched the selected ID order.

| Pre-ack byte control | J1 aborts replayed | J2 aborts replayed |
| --- | ---: | ---: |
| First frame incomplete | 0 | 0 |
| First record complete | 1 | 0 |
| Seven bytes missing at end | 15 | 0 |
| Entire group bytes present | 16 | 16 |

All eight cases matched in both normal and race. J1 can expose a
prefix of complete records; J2 does not expose a partially sealed
group. This is one reason MA3231 would leave J1 serial. A complete
byte image may replay before an API acknowledges it. This is a
controlled truncation test, not a simulated disk power-failure claim.
