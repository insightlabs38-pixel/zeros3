# MA3039 · Preferred DF92/93 portfolio with bundle reader improvements

Apply [one patch](sealed-df9293-comprehensive-audit-portfolio-with-bundle-reader.patch) directly to integrated `619728c8156c3cf814211c0eee9e356c83e35194`, source blob `bcdd973656f44d850732d9949b40186f7c7b0b07`. Do not stack it onto MA3030. This includes the previously qualified MA3030 components and adds MA3033's bounded verified manifest rows and lazy payload-error diagnostics. It excludes typed incoming import (MA3037), and does not yet include MA3040.

33 focused groups and 33 race groups passed. Signed archive queries and exact ranges, abrupt publication, peer cancellation, repeated blocks, exact order and I/O errors, and portable restore all passed. One producer stamp was refreshed; the producer closures are unchanged. Both Linux builds and an exact no-fuzz reapply passed. No full root-suite run claimed.
