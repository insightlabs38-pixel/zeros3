#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."
mkdir -p ma3349/inputs ma3349/raw
get() {
  local name="$1" sha="$2" localpath="$3" url="$4" out="ma3349/inputs/$1" a
  if [[ ! -s "$out" ]];then
    if [[ -f "$localpath" && "$(sha256sum "$localpath" | cut -d' ' -f1)" = "$sha" ]];then ln -sfn "$(pwd)/$localpath" "$out"
    else
      a="$(mktemp ma3349/inputs/.down.XXXXXX)"
      if curl -fsSL --connect-timeout 12 --max-time 85 --retry 1 "$url" -o "$a" && printf '%s  %s\n' "$sha" "$a" | sha256sum -c -;then mv "$a" "$out";else rm -f -- "$a";return 1;fi
    fi
  fi
  printf '%s  %s\n' "$sha" "$out" | sha256sum -c - >/dev/null
  sha256sum "$out"
}
{
  get curl-8.24.0.tar.gz 879678355aba249bff88332d297dae28c606dbd435720faa52d166c2abf15ef4 lr737/fixture/curl-8.24.0.tar.gz https://curl.se/download/curl-8.24.0.tar.gz
  get cmake-4.3.6.tar.gz 5f5ec0f2ca66b77bbf283279d2970b8dcf80d0423add634a9046f193aaf286ef lr735/fixture/cmake-4.3.6.tar.gz https://codeload.github.com/Kitware/CMake/tar.gz/refs/tags/v4.3.6
} >ma3349/raw/input-sha256.txt
