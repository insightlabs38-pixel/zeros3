#!/bin/bash
set -euo pipefail
base="$PWD/ma2622/src/zeros3.go"
test "$(git hash-object "$base")" = 32f927e5b3d77ee3ae703a93dfe0b6739fbc9627
python3 ma2593/patch.py "$base" ma2634/tmp/00.go
python3 ma2624/patch.py ma2634/tmp/00.go ma2634/tmp/01.go
python3 ma2626/patch.py ma2634/tmp/01.go ma2634/tmp/02.go
python3 ma2629/patch.py ma2634/tmp/02.go ma2634/tmp/03.go
python3 ma2627/patch.py ma2634/tmp/03.go ma2634/tmp/04.go
python3 ma2598/patch.py ma2634/tmp/04.go ma2634/tmp/05.go
python3 ma2637/patch.py ma2634/tmp/05.go ma2634/src/zeros3.go
