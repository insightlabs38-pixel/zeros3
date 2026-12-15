# MA3452: separate lost-journal CPU from noisy wall time
MA3448's large exact reservation reduced allocated bytes, but its
small fixture had an implausible wall-time difference even though
it cannot enter the reserve branch. Keep two distinct control
labels executing identical code (A/A), count actual reservations,
sync each incoming fixture before timing, and compare process CPU
as well as wall time. Preserve original lost-suffix bytes, exact
redo count and signed reads. No timing promotion from an A/A
failure or noisy elapsed signal.
