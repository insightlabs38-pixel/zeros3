# SHA-pinned release data: assembly and prefix interaction
Compose the two clean candidates only in a test engine. Use
real archives (curl and CMake) in valid S3 multipart sizes,
five same-work arms (repeated stock, prefix-only, raw-only,
combined), and both settled-prefix and disabled-prefix
routing. Disabled prefix is an attribution control, not
a proposal. Verify genuine signed complete/ETag/GET bytes
and physical raw packed inputs. Report ready prefix coverage
and allocations/timing separately; do not add standalone
savings since the prefix can eliminate some assembly reads.
Replay provenance from existing SHA-pinned fixture prepares.
