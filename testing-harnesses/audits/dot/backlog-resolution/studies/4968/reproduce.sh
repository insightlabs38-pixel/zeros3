#!/usr/bin/env bash
set -euo pipefail
root=${1:?fixture directory}
mkdir -p "$root"
curl -fLsS https://ngi-igenomes.s3.amazonaws.com/igenomes/Homo_sapiens/UCSC/hg38/Annotation/Genes/genes.bed -o "$root/hg38.bed"
curl -fLsS https://ngi-igenomes.s3.amazonaws.com/igenomes/Mus_musculus/UCSC/mm10/Annotation/Genes/genes.bed -o "$root/mm10.bed"
(cd "$root"; sha256sum -c <<'SUM'
05ff36fcd337ecad49f6756cafead556db51d5099ffc93381ab45087c25d9ff4  hg38.bed
d61060dc24fd557e0b31a470e94186d49ed3121ec1b5e2afe1d4eb785e8dd4a4  mm10.bed
SUM
)
