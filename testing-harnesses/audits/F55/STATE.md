# F55 state

Status: active
Owner token: 1b39b787994f7dd6f3d2c1837b78fb77
Lease: held until 2026-12-24T14:22:19Z (claimed 2026-12-24T13:07:19Z by owner token); renewed every 45-60 min while active.
Branch: audit/f55-image-histories, directory testing-harnesses/audits/F55 only. Branch base 71678f1da (audit base used by F31-F53).
Engine pin: research/next d1a28c22c (DF164-DF167 COMPLETE and INTEGRATED; report-only commit over the tested tree 5eca37281,
engine blob ca04c184dc20f8353691dccc71b1bb361f26540d; fast and authority gates pass on 5eca37281 per DF167 raw/gate.txt).
DF168 and DF170 are READY (not integrated), DF169 and DF171 active, all on d1a28c22c: read-only, not depended on.
Predecessor: the prompt names F54; the user authorized two audits at once (timeline message 2026-12-24T10:00:24Z, "because of
the delay you have permission to run 2 in parallel"), so F55 does not wait for F54_COMPLETE and does not touch
audit/f54-mixed-field-numerical (F54 active, claimed 2026-12-24T12:14:56Z). Closed predecessors verified 2026-12-24T13:07:19Z:
F53_COMPLETE 3e4982428, F52_COMPLETE 7b0be7666, F51_COMPLETE 7aeabee10, each with author and committer
insightlabs38-pixel, no trailers, lease released.

## Remaining obligations
Everything in the F55 prompt: read DF140/F46, DF148-151/160, DF106/109/110/119/121/138, Atlas C/G2/E2/R4/R7, QCOW2/VHD/VMDK
and QEMU/RBD methods; image-history fixtures; native capture/reuse prototypes; dev and held-out measurement; patches; report.
