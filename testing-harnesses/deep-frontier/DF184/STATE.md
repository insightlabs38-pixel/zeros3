# DF184 state

- Status: ACTIVE. Contributor slot 1 of group DF184/DF185/DF186/DF187. DF187 integrates, qualifies and publishes.
- Owner token: df184-6bd5abe901d9. Lease expires 2026-12-25T11:12:45Z
- Baseline pin: research/next a0aeb32a4681c0bf60b7ec7102d50190fdcaf7b2 (DF180_COMPLETE DF181_COMPLETE DF182_COMPLETE DF183_COMPLETE
  DF180_DF181_DF182_DF183_INTEGRATED, all leases released), engine blob dcbaf79327671f8c20b13daad7812cee6402e692.
- Predecessor slot DF180: READY f90d918d, lease released, merged in the pin. No recovery was needed.
- Built and tested: section 16zn, command `owner`, `/_zeros3/v1/owner`, path prefix `/_zeros3/owner/NAME/`; larger commit groups are halved. raw/ has the comparison.
- Next: planted defects (code/defects.py), final targeted tests on the frozen engine, README.
