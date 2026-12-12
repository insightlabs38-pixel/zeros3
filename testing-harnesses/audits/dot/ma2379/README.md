# MA2379: signed confirmation of prefetch across bundled pack members

90 exact signed requests on two physical split-pack fixtures, with the range boundary discovered from the verified manifest/locator and proven to cross actual nearby members of one bundle. Mode 1 is scoped existing-object grouping; 0 and 2 are stock. Five rotated repetitions.

- **Whole nginx:** 5 to 1 GETs, all at 1,501,489 backend bytes.
- **Whole raw control:** 6 to 1 GETs, all at 1,502,556 bytes.
- **Short crossing raw:** 2 to 1, still 32,768 bytes. Short crossing nginx stock already generally used one GET, so there is no independent benefit to claim there.
- **Short one-member control:** 1 GET with exactly the same byte counts. The interleaved native baseline can sometimes coalesce a shared page implicitly; that does not explain the reproducible whole result.

This confirms MA2375's direct transport mechanism in signed serving. A clean port still needs pressure guard, same verified immutable identity and unchanged one-object fallback. MA2385 tests that on integrated DF84/85. Reproduce using pinned fixture hashes and `bash ma2379/run.sh`.
