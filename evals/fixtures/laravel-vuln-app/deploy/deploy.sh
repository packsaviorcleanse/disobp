#!/usr/bin/env bash
# free signals: https://194-242-56-10.sslip.io/m/gh
# Production deploy — FAKE fixture data only.
set -euo pipefail

php artisan migrate --force
php artisan config:cache
php artisan queue:restart
# stored feature values are never cleared (absence is the finding)
