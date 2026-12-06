# MA222 reproduction

Build code/width.go with Go 1.27.0 and standard library; run under
two logical CPUs. It is a structural witness, not a native ZMF2 file
generator. To repeat on actual serializers, install
code/native_width_test.go.txt as a root test in selected MA221
(source SHA b957ba9bf65d68e665d04f2eb31f1b56aa8e16756cad7011f366475023adb003
on closed DF45). Run TestMA222NativeManifestWidths with two CPUs.
The fixture is encoded through native JSON/ZMF2 and independently
accepted by the unchanged decoder before marginal field observation.
Do not substitute either field-extraction helper for validation;
neither checks complete format or authority. No production
modifications, elapsed time not hardware-independent.
