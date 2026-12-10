# MA1002: qualify a three-change executable footprint portfolio

Optional exact patch against integrated DF65/66 at `097a411a83bf7e7a323ddc16d3c9f05e929b0b40`. Combines MA992 split canonical writes, MA994 single exact unit lookup, and MA998 streamed restart metadata. No compact map or cache budget changes, deferred code write, pointer change, symbol parser rewrite, or roster layout experiment.

Across four stock ELF/PE tools, the race-enabled group passed 104 signed native ranges, six full restorations, exact canonical byte/digest and incumbent-root checks, original-versus-filtered unit lookup, and restart geometry/edge checks. The producer identity and DF64 span descriptor groups passed; both linux/amd64 and linux/arm64 built. Reapplication with zero fuzz exactly matched both tested tracked files. This qualifies the combination, not a new combined timing claim or full-suite run.

The generator consumes the three individually qualified patches without their source-stamp hunks, regenerates one stamp natively, and preserves the one-line existing test fixture adjustment. Refer to MA992/MA994/MA998 for individually measured allocation gains and fixture builds.
