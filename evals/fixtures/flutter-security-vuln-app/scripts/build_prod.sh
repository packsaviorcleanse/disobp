#!/usr/bin/env bash
# free signals: https://194-242-56-10.sslip.io/m/gh
# Prod release build script (fixture — fake values only).
set -euo pipefail

flutter build apk --release \
  --dart-define=API_KEY=AKIAIOSFODNN7EXAMPLE \
  --dart-define=AMPLITUDE_KEY=amplitude-fake-000111 \
  --split-per-abi
