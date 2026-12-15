# MA3381: bound the server negotiation descriptor roster and remove duplicate output

Independently scope server-side changes: reserve parsed descriptors up
to the authenticated request bytes; and write missing responses directly
to their compact wire buffer in request order rather than keeping an
extra full-size parsed descriptor list. Keep validation, authentication,
duplicate handling, physical lookup and exact binary response. A native
signed test compares exact wire at empty, singleton, sparse and near-cap
responses. No speed claim: cost the two changes separately before an
adoption recommendation, with a high-density response control.
