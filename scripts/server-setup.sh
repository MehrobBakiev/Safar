#!/usr/bin/env bash
# Puts the SAFAR public demo on this server with a permanent Tailscale Funnel address.
# Fresh Ubuntu 22.04/24.04 or Debian 12, as root:
#   curl -fsSL https://raw.githubusercontent.com/MehrobBakiev/Safar/main/scripts/server-setup.sh -o safar-setup.sh
#   sudo bash safar-setup.sh tskey-auth-XXXX
# Run it again without the key to pull new code and rebuild; the address stays the same.
# Details: docs/PUBLIC_DEMO.md
set -euo pipefail

REPO_URL="${REPO_URL:-https://github.com/MehrobBakiev/Safar.git}"
BRANCH="${BRANCH:-main}"
DIR="${SAFAR_DIR:-/opt/safar}"
export TS_AUTHKEY="${1:-${TS_AUTHKEY:-}}"

if [ "$(id -u)" -ne 0 ]; then
  echo "Run as root: sudo bash $0 [tskey-auth-...]" >&2
  exit 1
fi

echo "==> System packages"
export DEBIAN_FRONTEND=noninteractive
apt-get update -qq
apt-get install -y -qq ca-certificates curl git make python3 >/dev/null

if ! command -v docker >/dev/null 2>&1; then
  echo "==> Docker"
  curl -fsSL https://get.docker.com | sh
fi
systemctl enable --now docker >/dev/null

# Building MinIO and Next.js needs several GB of memory: add swap on small servers.
mem_kb=$(awk '/MemTotal/ {print $2}' /proc/meminfo)
if [ "$mem_kb" -lt 8000000 ] && [ -z "$(swapon --show --noheadings)" ] && [ ! -e /swapfile ]; then
  echo "==> 4 GB swap file"
  fallocate -l 4G /swapfile || dd if=/dev/zero of=/swapfile bs=1M count=4096 status=none
  chmod 600 /swapfile
  mkswap /swapfile >/dev/null
  swapon /swapfile
  echo '/swapfile none swap sw 0 0' >> /etc/fstab
fi

echo "==> Code in $DIR"
if [ -d "$DIR/.git" ]; then
  git -C "$DIR" pull --ff-only origin "$BRANCH"
else
  git clone --branch "$BRANCH" "$REPO_URL" "$DIR"
fi
cd "$DIR"

echo "==> Images (the first build takes 15-30 minutes)"
make init
docker compose build minio
docker compose build web

echo "==> Public demo"
make demo-server

cat <<EOF

Done. The address is saved in $DIR/.cache/public-demo/url.txt
Once, in the Tailscale admin console: Machines → safar → … → Disable key expiry.
Without it the server leaves the tailnet after the key expiry period (180 days by default)
and the address stops working.
EOF
