# MA3455: bound native signed-stream transport scratch on both peers
The signed native stream already validates every stored length in
its plan. Size receiver scratch from the largest declared wire
record; size sender signature scratch from the maximum of plan
header, any stored record and the terminator, plus the existing
signature framing reserve. Test receiver and sender independently
and together on real authenticated tiny/mixed/full-size raw and
compressed wire cases. Decode, digest, verified-prefix/error
ordering, signing and object semantics remain unchanged.
