# Fresh region patch preparation

Shallow-fetched only exact DF79 close 22ab85f50dd6e1d7c6a92a99bb0d6b90ff62caf1
and audit commit 34737ef4a7a410cb2a2d999f1182520304611f82 into an
empty repository. The region runner applied both independent
modes with zero fuzz and reproduced their qualified engine blobs:

- `workspace`: f7986f6795084789c0a752432133dc07360d6945
- `postings`: f9cd28d70b1fc2deae0c35818d0642fb0d6cddd9

This was preparation-only; no already-passed tests were repeated.
