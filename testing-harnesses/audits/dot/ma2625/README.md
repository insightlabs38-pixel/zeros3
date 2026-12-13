# MA2625: test restore ABA against the sealed directory fix

MA2601 protects a changed manifest ID; ZeroS3 restore intentionally
makes the original manifest ID and ETag current again under a new
journal publication sequence. In a local signed directory fixture,
commit once, let an independent writer restore the original
version, and then lose the response from the earlier commit.
Require that recovery preserve the restored current root and the
unchanged neighbor. Pin the sealed MA2615 fix (not stock DF88)
to distinguish the untested restore edge from the fixed
ordinary same-ETag version case.

Both runs on the sealed engine showed the same outcome:
original sequence 2, deliberate restore at sequence 5 with
the original manifest ID and ETag, then an unrecognized
retry at sequence 6. The restored body was no longer
current; the sibling stayed exact. The previous three
owner lost-reply scenarios still passed. test_exit=1 is
the intended red regression proof for MA2626.
