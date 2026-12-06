# MA223 reproduction

Use Go 1.27.0. Build the two standalone files independently (rename
each from .go.txt) for proof of scalar, binary-seek and bounded
short-scan merges. reused_output_panel.go.txt preallocates identical
destination capacity, then runs 16 loops per timed group and includes
an unmodified stock twin. Inputs have exact rows sorted by key and
separate immutable ownership. The allocation panel is historical
pilot only.

For native results apply patches/sparse-copy-lab.patch to selected
MA221 (b957ba9bf65d68e665d04f2eb31f1b56aa8e16756cad7011f366475023adb003).
Install and run one test file at a time:
native_test.go.txt or native_gc_control_test.go.txt as ma223_test.go.
Run TestMA223NativeDescriptorMerge on two logical CPUs. The guarded
experiment always preserves original target proof; test compares the
whole encoded frame to an independent target and rehashes base after
the loop. No production source selected; all patch switches lab only.
