# MA4600: verify the identity of the inventory actually consumed

The image walk already computes the SHA and length of the inventory
stream that supplies its file traversal. Require that exact digest to
match BACKUP.json or, for resumed backup publication, the registered
inventory. When recorded length is available, check it too. The
existing before/after head checks and whole remote proof remain;
the patch adds no repeat read, new format or publication step.

The patched local artifact test accepted the correct recorded digest
and directory coverage and refused incorrect expected digest/length
in ordinary and race. Affected DF38/119 owner tests, both Linux build
receipts and the exact inverse are recorded separately. This is not
a concurrent filesystem fault simulation or an external backend test.
