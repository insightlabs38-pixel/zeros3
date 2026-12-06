# ZeroS3 Dot research state

- LR89 COMPLETE. Frozen width-preserving templates cut Apache and OpenSSH bytes, but the native decoder still costs around 1.8× at 64 KiB. No engine patch or default; preserve cold-archive evidence.
- Preferred source remains MA147 771d719ec59582c33b63ddcb1830da994f8c3a8160f4534075d5cc966cac5353 on closed DF44 f59a37a6a703ecfe893fb522540d822336de658b.
- Next MA148: audit repeated blocked record table allocations, distinguish transient decoder ownership from cached remote/index readers, and verify exactness. Only audit/dot.
