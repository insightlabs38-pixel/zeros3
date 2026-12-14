# MA3014 · Avoid rebuilding both sides of an equal object diff

The current DF93 client builds digest membership before checking
ordered equality, then walks the common prefix again for the
divergence offset. Combine the two ordered comparisons. If the
full ordered rows and size are equal, count distinct digests
only once and reuse the already summed occurrence bytes. Do
not infer content equality from either size or ordered chunk
rows when both whole-object identities are known. Atomic
network concurrency and error attribution remain unchanged.

Test equal/repeated, late-edit, redistributed, disjoint and
empty inputs. The independent oracle and real signed descriptors
must match every result field, not only the shared count.
