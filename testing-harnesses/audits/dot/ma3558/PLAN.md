# Port independently tested multipart selectors to the current owner
The exact DF104/105 engine still has the incumbent full numeric
sort with Store.mu held and filters the multipart upload cursor
after sorting. Bring forward only the proven MA3211 selectors
from MA2410/MA2411, not the older composite roster cache or any
other bundle. Historical generators and oracle fixtures are
checked in under archive with an immutable branch reference
and SHA-256 manifest.

Use exact old/current pointer, pagination and truncation controls
including defensive historical part numbers. Redo native signed
pages and restart tests on the actual DF104/105 producer, and
isolated method costs on dense/late and first-page controls.
Do not port the older timing or race receipt by assertion. No
persistent fields, new roster cache, or format change.
