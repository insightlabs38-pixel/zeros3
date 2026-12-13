# MA2539: build one descriptor roster from the verified served manifest

MA2538 removed fake query parsing. The current-object, non-closure
descriptor still builds a legacy manifest chunk slice, then copies it
into a different typed descriptor slice. Use the same verified
headServed path and produce the descriptor roster directly. Leave
retained-version and closure lookups on their old path. Test exact old
and new bytes on empty, small and whole authentic release objects,
including the real signed query endpoint. No wire or stored-format
changes. Run only after MA2538 native checks pass.

Result: all 36 arms and actual signed current, retained and closure
query replies matched. Curl spent ~30.7 KB vs 32.7 KB and CMake
68.4 KB vs 73.3–73.4 KB per descriptor, one allocation fewer each.
No broad timing claim. Four focused groups and two race groups passed.
The separate historical producer-binary fixture requiring an old Git
object was unavailable here; ordinary authority closure export passed
as the replacement coverage. Apply only over exact MA2538.
