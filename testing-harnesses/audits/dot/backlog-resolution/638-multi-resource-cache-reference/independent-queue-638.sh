#!/bin/bash
W="$1";P="$W/multibudget638-study";echo "unit=638 start=$(date -u +%FT%TZ)"
python "$P/model.py" "$W/archivecache635-study/panel.txt" > "$P/panel.txt" 2>&1;r=$?;echo "$r">"$P/panel.exit"
echo "unit=638 terminal=$(date -u +%FT%TZ) status=$r"
