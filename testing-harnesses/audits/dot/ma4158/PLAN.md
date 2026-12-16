# MA4158: can exact CLR bodies share after factoring operand values?

MA4138 sees distinct offsets with some identical bytes, yet raw body
pooling loses to independent compression. Test whether factoring
the parser-validated four-byte metadata operands reveals shared
shapes. Compare raw, split without pooling, and split with pooling.
Two sets of holes: IL token operands alone versus also the validated
local signature and typed handler token sites. Charge the original
operands, exact relative hole locations, lengths, ID stream and
lane headers. Rebuild every original method byte from each encoded
descriptor stream without executing any assembly, same four pinned
public assemblies and both 64 KiB and unbounded group controls.
Only a win over split-without-pool is evidence for adding pooling;
shipping CLR representation already factors some metadata. No
default or file-wide size conclusion from this lane-only price.
