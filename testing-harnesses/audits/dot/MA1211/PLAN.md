# MA1211: two independent read-index construction allocation paths

The offload read-index builder already hashes its entire local pack.
It then allocates a temporary blocked table or cited dictionary, copies
it into the side index, and materializes an unused three-array decoded
table to validate it. Factor those candidates separately: read directly
into growing output, and share the same validator without returning
lookups. Test raw address alignment, actual DEFLATE/LZRC tables and cited
dictionaries. Keep pack ID proof, record/header validation, index bytes
and signed replay exact. Do not change offload wire paths.
