# MA3135 · Avoid no-effect existence checks for repeated CDC pieces

A CDC option already charges one copy of each component. Once a
component is seen, repeating its storage-existence check cannot
affect that option's write cost. The experimental path bypasses
only repeats; every piece and read span remains present.

With real native stores and whole current-object checks after
reopening, the repeated fixture used 9 checks instead of 36 with
identical complete option graphs. The pinned curl archive control
had 80 distinct pieces and kept all 80 checks. Four graph arms and
the DF95/96 controls passed in both normal and race runs. These are
call counts, not throughput; the repeated body is generated.

MA3145 independently qualifies a clean path using one membership
test per existing component, including freshly staged and existing
control graphs. It is not yet an engine recommendation.
