# MA3824: exclude untouched executable exception windows

Native Go compiler and PE code bytes and actual protected matches
agree normal and race. The simple window guard eliminated map probes
outside known exception windows: 69,300 to 5,404 on compiler sparse,
and 69,608 to 15,738 on PE sparse. The ordered cursor removed the
remaining map probes but had only a small advantage over the guard.

Both trial arms won four or more of five ordinary comparisons in
each measured lane. On compiler whole, simple guard 0.668x and cursor
0.681x median relative to the first stock arm; on PE sparse 0.954x
and 0.952x. Sample sizes and instrumented region reads do not establish
a signed performance claim. Prefer testing the small metadata guard
before carrying the cursor's loop complexity.
