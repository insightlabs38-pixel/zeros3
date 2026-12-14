# MA3076 · Real namespace lookup and LIST comparison

Exact across 525 signed HTTP captures, 13 cursor shapes, and 4,188
point controls, using native namespace files, real curl/CMake release
keys, and independently constructed common prefixes. Each comparison
arm was paired five times against stock plus unchanged A/A.

The direct comparator cut paired median CPU 56.5% for a late LIST
over very long shared keys and 42.5% in the long point lane, all five
pairs. Actual archive filename cases were mixed: plain direct used
34% more CPU in the CMake LIST fixture and 5% less in curl; the
cheap-first-byte variant kept CMake near parity but used 9% more
CPU in curl. Unchanged A/A also varied. No allocation change.

Keep the broad comparator unchanged. A narrowly scoped candidate
should guard by substantial shared prefix and pass both ordinary
archive controls; the synthetic long-prefix result alone is not
enough to ship a default.
