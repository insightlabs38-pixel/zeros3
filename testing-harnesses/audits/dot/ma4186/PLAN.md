# MA4186: charge normalized CLR matching without clipping the complete default program

MA4174 finds useful normalized shapes, but cutting the entire generic delta
at all method boundaries is already a 3–22% size penalty across real pairs.
Keep the original generic operations across unmatched intervals; cut only
where a replacement is actually selected. Independently test coalescing
adjacent equal-source COPY and adjacent literal ADD runs, including a
generic-only coalescing control. Apply the existing native framed program
and exact full-file proof on the same locked pairs. No format, executable
deployment or decoder change. Report the incremental bytes and whether
reusing the old base is still worth considering when it would expire.
