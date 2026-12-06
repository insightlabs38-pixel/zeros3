# MA160

Use the MA159-selected source (e8f8f0ee…70b62), Go 1.27, and
a scratch package. Generate modes.go by calling gen.py BASE MODE
study for base, early, sized, 64k, direct, combined and prepending
package main plus imports cmp, crypto/sha256, encoding, errors,
io, runtime and sync. Add hash_test.go. Use file_hash_test.go.fixture
instead of hash_test.go for the file-backed comparison.

Apply selected.patch for the native tests. For independent native
open binaries use open_test.go, MA159_OPEN_N=40 or 4200 and matching
MA159_STORE fixtures. Run TestMA159PrepareOpen once on an empty
directory using the baseline; never rerun on the existing real
fixture. Then alternate TestMA159WarmOpen for both copies. To
reproduce same-binary comparisons instead use
pairgen.py BASE SELECTED and paired_open_test.go.fixture
as open_test.go. All timings use already prepared local warm stores.
