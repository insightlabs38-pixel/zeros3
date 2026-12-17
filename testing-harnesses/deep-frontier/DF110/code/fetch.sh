#!/bin/bash
# fetch.sh: authentic checkpoints for DF110 (resolve URLs at fixed revisions)
set -u
D=${DATA:-/home/user/df110data}; cd $D
g(){ [ -s "$3" ] || curl -sSfL --retry 4 --max-time 900 -o "$3.part" "https://huggingface.co/$1/resolve/$2" && mv "$3.part" "$3"; echo "$3 $(stat -c %s $3 2>/dev/null)"; }
mkdir -p pythia smol gguf
for s in 140000 141000 142000 143000; do g EleutherAI/pythia-14m step$s/model.safetensors pythia/p14m-step$s.safetensors; done
g EleutherAI/pythia-14m-deduped main/model.safetensors pythia/p14m-deduped.safetensors
g nz/pythia-14m-rm-full-hh-rlhf main/model.safetensors pythia/p14m-rm.safetensors
for s in 1680000 1920000; do g HuggingFaceTB/SmolLM2-135M-intermediate-checkpoints step-$s/model.safetensors smol/s135-step$s.safetensors; done
g prithivMLmods/SmolLM2-135M-GGUF main/SmolLM2-135M.Q8_0.gguf gguf/s135-base.Q8_0.gguf
g bartowski/SmolLM2-135M-Instruct-GGUF main/SmolLM2-135M-Instruct-Q8_0.gguf gguf/s135-inst.Q8_0.gguf
g joeshmoethefunnyone/pythia-70m-Q8_0-GGUF main/pythia-70m.Q8_0.gguf gguf/p70m.Q8_0.gguf
g joeshmoethefunnyone/pythia-70m-F16-GGUF main/pythia-70m.F16.gguf gguf/p70m.F16.gguf
g afrideva/pythia-70m-deduped-alpaca-cleaned-GGUF main/pythia-70m-deduped-alpaca-cleaned.q8_0.gguf gguf/p70m-alpaca.q8_0.gguf
