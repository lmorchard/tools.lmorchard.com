#!/bin/sh
# Periodic build and publish of tools.lmorchard.com on myriad-docker.
#
# Builds the catalog from local tools/ plus Linkding bookmarks tagged
# tools.lmorchard.com, then rsyncs dist/ to the aerostat02 edge.
set -e

DIR="$(cd "$(dirname "$0")" && pwd)"
cd "$DIR"

echo "=== tools.lmorchard.com run started: $(date -u '+%Y-%m-%dT%H:%M:%SZ') ==="

./tools-ssg --out-dir ./dist

rsync -rltvz --omit-dir-times --delete --max-delete=500 \
  -e "ssh -i /home/lmorchard/.ssh/tools-deploy -o StrictHostKeyChecking=no" \
  ./dist/ \
  webdeploy@aerostat02.lmorchard.com:

echo "=== tools.lmorchard.com run finished: $(date -u '+%Y-%m-%dT%H:%M:%SZ') ==="
