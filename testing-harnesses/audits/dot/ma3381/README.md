# MA3381: bound the server negotiation descriptor roster and remove duplicate output

Independently scope server-side changes: reserve parsed descriptors up
to the authenticated request bytes; and write missing responses directly
to their compact wire buffer in request order rather than keeping an
extra full-size parsed descriptor list. Keep validation, authentication,
duplicate handling, physical lookup and exact binary response. A native
signed test compares exact wire at empty, singleton, sparse and near-cap
responses. No speed claim: cost the two changes separately before an
adoption recommendation, with a high-density response control.

## Qualification
After setting fixture size from the actual populated roster, the
request contains exactly 4,096 descriptors including one duplicate.
Exact signed bytes on empty, singleton, sparse and capped cases,
10 ordinary and 10 race groups, both Linux architectures, and
forward/inverse all passed. The initial invalid fixture is retained
separately. This is DF103 and not a latency claim; temp buffer growth
under dense responses still needs a separate isolated price.
