#!/bin/bash
# extdev.sh: external references on the development families (run after the held-out queue).
while ! grep -q "done2" /home/user/f32/stage/raw/runs/heldout.log 2>/dev/null; do sleep 60; done
cd /home/user/f32; venv/bin/python -I stage/code/ext32.py data/d-tgz.tsv data/d-sdist.tsv data/d-gotgz.tsv data/d-goelf.tsv data/d-wheel.tsv data/d-model.tsv data/d-parquet.tsv data/d-sqlite.tsv data/ctl-rand.tsv > stage/raw/ext.dev.txt 2>&1
