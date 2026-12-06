# Reproduce MA163

Go 1.27, pinned two or four CPUs, GOGC=73, GOFLAGS='-p=1 -buildvcs=false'.
Use the detached DF44 selected chain through MA162 (source
50b33eff9e8f3cd2efc050165d8e3273af909b6ea644c125c4ec125b56aa3b2d).
For the window-control panel, generate the harness source using
LR100/code/gen.py and run this batch's code/gen.py on that source. Use
code/gen_lib.py on LR100's order.go.fixture and install that as order.go,
plus window.go.fixture as window.go. Add panel_test.go and wrappers_test.go.
Modes 0/1 are MA162 and LR100 adaptive; 2/3/4 are 64/128/256 prefix windows;
5/6 are 128/256 multi-probe windows.

For paired exact code generate using code/integrate.py BASE paired, then
gofmt. Copy code/paired_v2_test.go.fixture as paired_test.go plus
wrappers_test.go. Run TestMA163Paired, with MA163_OPEN_COUNT=off for the
uncounted confirmation. The earlier paired logs used integrate-v1.py
and paired_test.go. For native qualification apply selected.patch to BASE,
not to either test generator output. Use the full updated DF44 native
tests, bound_test.go, signed_test.go, and signed_group_test.go.
