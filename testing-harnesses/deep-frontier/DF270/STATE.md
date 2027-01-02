# DF270 state

- Status: ACTIVE. Contributor slot 3 of DF268-DF271; DF271 integrates, qualifies and publishes. Not the final qualifier.
- Owner token: df270-44cffee1c675. Lease claimed 2027-01-02T11:58:45Z, expires 2027-01-02T14:58:45Z.
- Baseline pin: research/next cd62e7e792a79ee058d6b00142d87c5ba508c3fa (DF264_COMPLETE DF265_COMPLETE DF266_COMPLETE DF267_COMPLETE DF264_DF265_DF266_DF267_INTEGRATED, all leases released),
  engine blob 08ae5dfe8dfbe46c8d827c5d97676c5ae8282722. Gates there (DF267 raw/gate.txt): fast 217 s and authority 1149 s, both PASS on d4848e63, after two repairs of old fixtures.
- Predecessor slot DF266: DF266_READY bcdb5c1d, released, integrated in the pin. No recovery needed. Launched 2027-01-02 (America/New_York), within EX-2026-12-22-01.

## Selected scope (section 16zz32; 16zz30, 16zz31, 16zz33 are left to DF268, DF269, DF271)
Values of ordinary record collections that are JSON documents, changed by RFC 6902 and RFC 7396 in segments cut at places of structure, which generations share.
Baseline: the value written whole (chunks of 64 KiB); also an overlay of patches. Invariant: the parts are a function of the canonical text alone; old generations never change.
Independent: code/oracle.py (RFC 6901, 6902, 7396, 8785), code/export_read.py (the format from an export's bytes).

## Progress
- Design and a prototype were made in scratch while the predecessor group was still open; nothing of this group was pushed or put into an engine branch before this pin.
- Next: the section on this pin, its tests in both modes, defects, lab on this pin, report, READY.
