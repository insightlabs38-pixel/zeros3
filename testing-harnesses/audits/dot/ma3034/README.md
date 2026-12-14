# MA3034 · Separate manifest read scratch and typed rows

On exact verified native full bundles, typed rows alone cut
allocation 7.0% shared and 11.2% unique, with CPU ratios
0.953/0.932 versus A/A 1.001/0.996. Reusable small-manifest
scratch alone saved ~3–4% allocation with no dependable CPU win.
Together, allocations fell 9.9% shared and 14.9% unique, but
CPU gains were not stronger than the typed-only arm.

Changes-only verifier results were near A/A; unique delta
allocation itself shifted 11.7% in A/A. No default from this
test alone. All 120 full/delta verifier reports and actual
packed/full/delta restore paths passed. MA3035 tests the shared
base reader separately; MA3036 compares the actual warmed
import path, where valid manifest bytes also reach callbacks.
