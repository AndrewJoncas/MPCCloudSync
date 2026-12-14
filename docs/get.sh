#!/bin/sh
# MPC Cloud Sync one-line installer. On the MPC, as root over SSH:
#   wget -qO /tmp/get.sh https://mpccloudsync.joncas.me/get.sh && sh /tmp/get.sh
# Picks the right download for this MPC, checks its SHA-256 and that the MPC runs 3.10.1 (the version with the
# app tiles in MENU), runs its installer (which restarts MPC), then
# retires the old "mpc-cloud" test build if it is there, keeping its sign-ins and folders.
# Options are passed to the installer: -y (don't ask), -n (don't restart MPC).
set -e
VERSION=1.2.1
REPO=https://github.com/AndrewJoncas/MPCCloudSync
SHA_armv7=b4e29aff2362bdad92f1a7698654c2809a7bdefa356241d069c4e4cb6a6012bf
SHA_aarch64=d176997154b4a48b8d6e739858046c09ab5a6566864e9b803e6b7a11d62f5941
NEW=/data/mpc-addins/mpccloudsync
OLD=/data/mpc-addins/mpc-cloud

die() { echo "error: $*" >&2; exit 1; }
[ "$(id -u)" = 0 ] || die "run this as root on the MPC"
case "$(uname -m)" in
    armv7*) A=armv7; SHA=$SHA_armv7 ;;
    aarch64) A=aarch64; SHA=$SHA_aarch64 ;;
    *) die "this is for an MPC (armv7l or aarch64); this machine is $(uname -m)" ;;
esac
fetch() {
    if command -v wget >/dev/null 2>&1; then wget -q -O "$2" "$1"
    elif command -v curl >/dev/null 2>&1; then curl -fsSL -o "$2" "$1"
    else die "neither wget nor curl found"; fi
}

W=$(mktemp -d /tmp/mpccloudsync.XXXXXX)
trap 'rm -rf "$W"' EXIT
Z=MPCCloudSync-$VERSION-mpc-$A.zip
echo "Downloading MPC Cloud Sync $VERSION ($A)..."
fetch "$REPO/releases/download/v$VERSION/$Z" "$W/$Z" || die "download failed (is the MPC online?)"
[ "$(sha256sum "$W/$Z" | cut -d' ' -f1)" = "$SHA" ] || die "the download doesn't match its checksum; nothing was installed"
echo "Checksum OK."
unzip -q "$W/$Z" -d "$W"
P="$W/MPCCloudSync-$VERSION"
chmod +x "$P/mpccloudsyncd"
"$P/mpccloudsyncd" --check-firmware || die "nothing was installed"
sh "$P/install.sh" "$@"

# The test build: 1.0 copies its sign-ins and folders when it first starts; once that has happened, remove it.
if [ -f "$OLD/uninstall.sh" ]; then
    if [ -f "$OLD/config.json" ]; then
        echo "Waiting for Cloud Sync to take over the test build's settings..."
        i=0; while [ ! -f "$NEW/config.json" ] && [ $i -lt 90 ]; do sleep 2; i=$((i + 2)); done
    fi
    if [ ! -f "$OLD/config.json" ] || [ -f "$NEW/config.json" ]; then
        echo "Removing the old mpc-cloud test build..."
        sh "$OLD/uninstall.sh" -y
    else
        echo "Cloud Sync hasn't started yet. Once it shows in MENU, remove the test build with: sh $OLD/uninstall.sh -y"
    fi
fi
echo "Done. Open MENU and tap Cloud Sync. Setup and manual: https://mpccloudsync.joncas.me/"
