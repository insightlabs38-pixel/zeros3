#!/bin/bash
W="$1";P="$W/windowcache641-study";echo "unit=641 start=$(date -u +%FT%TZ)"
python "$P/model.py" "$P/input-635-panel.txt" > "$P/panel.txt" 2>&1;r=$?;echo "$r">"$P/panel.exit"
echo "unit=641 terminal=$(date -u +%FT%TZ) status=$r"
