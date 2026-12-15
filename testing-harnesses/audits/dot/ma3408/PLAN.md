# MA3408: port the measured compact bulk negotiation server path

MA3381 sealed the code on DF103; MA3397 separately measured it on
DF104/105 in signed loopback. The input reserve retained the
physical authenticated-body cap and saved ~0.70 MB per 4,096
record request in all output densities. Direct reply generation
mainly saves allocations when many are missing. Keep byte-exact
response, signed and malformed framing controls, read-only behavior
and physical layout cases. Advance the same two narrowly scoped
edits, not the lab mode flags. Ten focused, nine runtime race
groups and both Linux builds are expected; timings are not a WAN claim.
