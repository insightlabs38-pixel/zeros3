#!/bin/bash
W="$1";P="$W/lrc648-study";echo "unit=648 start=$(date -u +%FT%TZ)"
python "$P/model.py" "$P/input-643-panel.txt" > "$P/panel.txt" 2>&1;r=$?;echo "$r">"$P/panel.exit"
echo "unit=648 terminal=$(date -u +%FT%TZ) status=$r"
