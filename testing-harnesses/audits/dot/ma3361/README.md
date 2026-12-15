# MA3361: restore the pinned compiler if a cloud snapshot lacks it

The DF103 launcher now checks the audit-local compiler and
cache before native testing. Go 1.27.0 for Linux/amd64 is pinned
to the SHA-256 listed on [Go's official releases page](https://go.dev/dl/?mode=windows).
Absent compiler: download, verify, extract to a private
temporary directory, verify version, then install atomically.
A mismatched installed compiler is left untouched.

The real existing compiler was accepted without downloads;
an isolated mismatched compiler was rejected and remained
byte-for-byte intact. Those controls passed the updated
launcher test. The no-install path was used this run.

The official archive was also streamed and its full SHA-256
matched the pin without keeping a second installation. No
current build was stopped or replaced.
