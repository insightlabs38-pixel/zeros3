# MA1852: Qualify sized physical pack verification buffers

Standalone DF79 patch. Use the validated index's largest actual stored
record and required decoded record for buffer sizes. Raw dictionary
records and native dictionary decoding retain their previous behavior.
Byte framing and all structural, header, record and body checks remain
the same. No change to the normal deep command's separate header pass.

Zero-fuzz exact reapply, unchanged producer output sums, six focused
and five race checks, Linux amd64 and arm64 builds. The actual sealed
scrub report and direct physical verifier agreed across raw,
DEFLATE, small and wide fixtures. Existing exact-verify equivalence,
read/preset controls and pack layout tests passed. No full-suite claim.

See [MA1860](../MA1860/) for actual sealed scrub: 20 small DEFLATE
packs allocated 12.20→1.83 MB on its paired fixture. Ordinary
`Verify(true)` in [MA1856](../MA1856/) did not share that gain.
