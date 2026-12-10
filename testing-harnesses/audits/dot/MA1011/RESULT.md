# MA1011: qualify exact bit-patch cross-source COPY join

Standalone patch against integrated DF65/66 `097a411a83bf7e7a323ddc16d3c9f05e929b0b40`. Only after a verified COPY crosses its first source member, allocate the existing bounded byte count as capacity. Preserve direct single-source views, source verification/accounting, signed behavior and stored programs. No sparse original-cache change or new decoder policy.

The MA1005 screening experiment measured 16.7–27.6% lower allocation on its fine-grained shifted fixture with unchanged source loads/bytes; standard aligned control was flat. The clean test used different tools and valid 3-bit-shifted/byte-aligned programs, and passed 144 native signed ranges, both complete native restores, and the existing shifted program test. No universal time claim.

Scoped race, producer identity and DF64 span descriptor passed. Both Linux builds and exact zero-fuzz patch application verified. No full suite or production changes.
