# MA2519: exact typed source-describe envelope construction

LR744 removes unnecessary destination rows, but a source still needs the
full descriptor. Compare the existing generic JSON envelope with a typed
builder that marshals each row with the same JSON encoder and emits the
fixed surrounding syntax once. No input RawMessage is accepted by the
candidate; error and object bodies come from typed JSON marshaling. Body
equality covers Unicode, HTML escaping, metadata, empty and partially missing
inputs, and large release rosters. No signed or server-path claim here.
Native work would also have to charge the existing control limit before
any output and preserve reply order and error status.

All 45 arms emitted the exact stock bytes. Median encoding on the wide
curl roster was 0.69–0.85→0.44 ms; wide CMake was 2.96–3.32→1.66 ms
with 3.65→2.57 MB allocated. The 512 small-file lane improved too;
the mixed half-missing lane used more allocation calls but fewer bytes.
Native method, response limit, and signed read checks are separate (MA2521).
