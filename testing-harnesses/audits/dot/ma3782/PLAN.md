# MA3782: pin DF108/109 integration read-only

Research owner a3312015460ea99e451a681aafd875b38edab760 closes
DF108/109. The owner reports fast and authority validation on
c6240416f7f059e6feb3982709a5650ada9e9d8d, with only reports/state
changed in the close. Independently verify all 377 root Go/module
blobs from tree bdc32ca2ea4745dde3f6d62d2c0ac057f6a424f2.
Five blobs differ from DF106/107 and both old patch stamps stay
with their previous owner.

Run the six new runtime groups, the producer check, race on the
new groups and Linux amd64/arm64. This is not the upstream full
fast/authority replay. Start independent review of Git pack
inflation and archive representation lifecycle, plus executable
normalization checkpoints, cold range work and plan/write pressure.
Retain exact old-owner artifacts and only publish to audit/dot.
