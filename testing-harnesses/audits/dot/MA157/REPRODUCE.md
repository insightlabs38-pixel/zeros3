# MA157 reproduction

Use the LR93 source (3ce6d5e0…fcf85) in scratch, Go 1.27. Use
raw/corpus-sha256.txt and set MA157_DICT_INPUT to LR92's OpenStack.bin.
Generate modes with:

```sh
{ printf 'package main\nimport ("sync";"sync/atomic";"fmt")\n'
  for x in base rw share both; do
    python3 src/gen.py "$BASE" "$x" study
  done
} > modes.go
```

Copy native_local_test.go and paths_test.go, then run
TestMA157NativeLocal, TestMA157Warm and TestMA157PathsFailure,
with separate GOMAXPROCS=2 and 4 pinned measurements. Remote
reproduction adds native_remote_test.go and the baseline's native
DF22/23/33 test dependencies, run three copies of TestMA157NativeRemote.
It uses an in-process loopback server, no cloud credentials. The
fallback pass removes only the test stub's optional read index.

Apply patches/selected.patch for selected_test.go and ordinary/native
race tests, and retain the generated study modes. See TESTING.md.
