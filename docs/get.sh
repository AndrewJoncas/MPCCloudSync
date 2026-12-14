#!/bin/sh
# MPCCloudSync one-line installer. On the MPC, as root over SSH:
#   wget -qO /tmp/get.sh https://mpccloudsync.joncas.me/get.sh && sh /tmp/get.sh
# Picks the right download for this MPC, checks its SHA-256, runs its installer (which restarts MPC), then
# retires the old "mpc-cloud" test build if it is there, keeping its sign-ins and folders.
# Options are passed to the installer: -y (don't ask), -n (don't restart MPC).
set -e
VERSION=1.0.0
REPO=https://github.com/AndrewJoncas/MPCCloudSync
SHA_armv7=5ae3dce0ed53aec7f21f72057817317af40592ae8197d4117b7cd33aff63509f
SHA_aarch64=ed1f0bef60893db5797144c67333f7d3933a9dc31350ef3fe0918b0268430acc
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
echo "Downloading MPCCloudSync $VERSION ($A)..."
fetch "$REPO/releases/download/v$VERSION/$Z" "$W/$Z" || die "download failed (is the MPC online?)"
[ "$(sha256sum "$W/$Z" | cut -d' ' -f1)" = "$SHA" ] || die "the download doesn't match its checksum; nothing was installed"
echo "Checksum OK."
unzip -q "$W/$Z" -d "$W"
sh "$W/MPCCloudSync-$VERSION/install.sh" "$@"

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
