# DF151 state

- Status: ACTIVE. Owner token df151-26d199bda6ac. Lease expires 2026-12-23T15:21:49Z (renewed at checkpoints). Integrator slot 4 of DF148-151.
- Baseline pin: research/next 1fc9e1f78ea8fee80fd1e4dcdf62f056dd8012de (DF144_COMPLETE DF145_COMPLETE DF146_COMPLETE DF147_COMPLETE
  DF144_DF145_DF146_DF147_INTEGRATED, all leases released), tested source e520a421, engine blob de6605d6d733d87d1abbf3f839be305e9b36b86d.
- Recovery: none needed. DF147 is published and released.
- Merged, each READY on the pin with its lease released: DF148 d426e105, DF149 ae17ef13, DF150 6d504c20.
- Frozen candidate: 2996c9e967275706d5b14f7024ba9048a7ffa153, engine blob 1be0c76010f119388385ab7edc7e3e4ec959ecc0; later commits hold only this directory.
- Done on it: named tests of the group in both modes, race, planted defects at the merge seams, maps, producer stamp, 43 measured costs.
- Next: scripts/validate.sh fast, then authority, once each, in sequence (logs /tmp/zeros3-validate, receipts raw/gate.txt); then the
  report, publication to research/next, lease release.
