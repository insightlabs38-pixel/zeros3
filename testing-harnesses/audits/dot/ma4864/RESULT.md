# MA4864: exact borrowed chunk views, noisy end-to-end allocation

Real 256 MiB streamed object (3,073 ordered references with repeats),
empty and short objects, retained version after current replacement,
snapshot lookup and real snapshot session. Every signed HTTP/2 body
and existing framing header matched between copied and borrowed views
in normal and race. Empty list remained JSON []. The compile-time
field/tag guard permits this borrow without unsafe type conversion
or a global alias between request and storage types.

The copy's nominal requested data is 73,752 bytes for the wide case.
Ordinary snapshot/session median within-round allocation differences
were ~71/95 kB, and race ~77/74 kB. The live/retained ordinary
medians moved by up to ~1.9 MB with encoder/transport allocation noise;
race retained did not reliably improve. Do not attribute the megabyte
shift to a 74 kB backing slice or claim a speedup. Isolate the typed
serializer allocation in MA4872 before considering a narrow carry.
The larger compact streaming MA4870 trial remains independent.
