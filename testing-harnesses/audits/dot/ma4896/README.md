# MA4896: composed compact peer descriptions from pristine DF123/124

This is one producer stamp and one forward/inverse pair, not a stack
of MA4880, MA4886, and MA4894. The sender still selects the same current
or retained state, verifies its manifest and authority, and applies the
same existing native batch admission budget. Exact old signed v1 and
v3 response JSON and compatible fallback remain the contract.

- Direct v1 wide current, non-closure: bounded compact manifest writer.
- Native batch: the same canonical current descriptor can fill its own
  admitted exact-size internal capture. A too-large item still reports
  the original nested refusal; aggregate batch admission is unchanged.
- Wide native envelope: large item bodies write directly in bounded
  pieces. Many small bodies use a fixed 32 KiB coalescer. Small total
  envelopes, retained, closure, snapshot and other protocol paths remain
  on the corresponding verified original rules.

The supporting paired experiments are [MA4878](../ma4878/RESULT.md),
[MA4890](../ma4890/RESULT.md), and [MA4892](../ma4892/RESULT.md). Their
allocations and wall medians use different fixtures and controls; do
not add percentages across the three. This is not an upstream merge
or a general adoption claim.

Fifteen focused ordinary and fifteen race groups passed, including
wire-exact HTTP/1 and HTTP/2, native reserve and fanout, independently
bounded single-item and batch refusal, retained/snapshot callers,
short writes, early closes, and DF86 fallback. Seven additional
signed/writer groups passed with retire-all. The original three
focused historical retire-all checks were compared to untouched
DF123/124: the same single pre-replication fixture failure occurred
on both, with the other two passing. Do not read parity as a green
original retire-all suite. The historical peer used the verified P7
generation, not a substitute.

Both Linux builds and independently verified exact forward/inverse
are included. The separate [MA4900 accounting patch](../ma4900/README.md)
is not included in this producer; do not layer its stamp.
