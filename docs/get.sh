#!/bin/sh
# MPC Cloud Sync one-line installer, run as root on the MPC. Over SSH, or typed in Developer Mode on the MPC:
#   wget -qO- mpccloudsync.joncas.me/i | sh
# BusyBox wget doesn't check the website's certificate; the zip it then fetches is checked against its SHA-256.
# Picks the right download for this MPC, checks its SHA-256 and that the MPC runs 3.10.1 (the version with the
# app tiles in MENU), runs its installer (which restarts MPC), then
# retires the old "mpc-cloud" test build if it is there, keeping its sign-ins and folders.
# Options are passed to the installer: -y (don't ask), -n (don't restart MPC).
# Everything is in main(), so sh has read the whole script before anything runs (it may come through a pipe).
main() {
set -e
VERSION=1.2.17
REPO=https://github.com/AndrewJoncas/MPCCloudSync
SHA_armv7=fc56342e2b96559e40f667bb084cc533ea0227d60c05469ed008a91e474c8662
SHA_aarch64=05c0a39d9b3b41fd6cfb7d04f614fd5e2d05b5bd74933da7d92ef3a5d6851ccf
NEW=/data/mpc-addins/mpccloudsync
OLD=/data/mpc-addins/mpc-cloud

die() { echo "$*" >&2; exit 1; }
[ "$(id -u)" = 0 ] || die "Run this command as root on the MPC."
case "$(uname -m)" in
    armv7*) A=armv7; SHA=$SHA_armv7 ;;
    aarch64) A=aarch64; SHA=$SHA_aarch64 ;;
    *) die "This command is for an MPC (armv7l or aarch64). This machine is $(uname -m)." ;;
esac
fetch() {
    if command -v wget >/dev/null 2>&1; then wget -q -O "$2" "$1"
    elif command -v curl >/dev/null 2>&1; then curl -fsSL -o "$2" "$1"
    else die "This MPC has neither wget nor curl."; fi
}

# Piped into sh, stdin is the pipe: questions go to the terminal instead (or are skipped where there is none).
if [ ! -t 0 ]; then
    if (exec </dev/tty) 2>/dev/null; then exec </dev/tty; else set -- -y "$@"; fi
fi
W=$(mktemp -d /tmp/mpccloudsync.XXXXXX)
trap 'rm -rf "$W"' EXIT
Z=MPCCloudSync-$VERSION-mpc-$A.zip
echo "Downloading MPC Cloud Sync $VERSION for $A..."
fetch "$REPO/releases/download/v$VERSION/$Z" "$W/$Z" || die "The download failed. Check that the MPC is connected to the internet. Nothing was installed."
[ "$(sha256sum "$W/$Z" | cut -d' ' -f1)" = "$SHA" ] || die "The download doesn't match its checksum. Nothing was installed."
echo "The checksum is correct."
unzip -q "$W/$Z" -d "$W"
P="$W/MPCCloudSync-$VERSION"
chmod +x "$P/mpccloudsyncd"
"$P/mpccloudsyncd" --check-firmware || { echo "Nothing was installed."; exit 1; }
# Up to 1.2.1 the tile's picture was page.png, which made another addin's copy of the tile shim show a second tile
# named "Plugin Manager". The installer doesn't remove files a new version no longer has, so remove it here.
rm -f /data/mpc-addins/mpccloudsync/page.png

# The rest restarts MPC. In Developer Mode on the MPC this shell is part of MPC and stops with it, so there it runs on in
# its own systemd unit after asking here.
cat > "$W/finish.sh" <<FINISH
set -e
sh "$P/install.sh" "\$@"
OLD=$OLD NEW=$NEW
FINISH
cat >> "$W/finish.sh" <<'FINISH'
# The test build: 1.0 copies its sign-ins and folders when it first starts; once that has happened, remove it.
if [ -f "$OLD/uninstall.sh" ]; then
    if [ -f "$OLD/config.json" ]; then
        echo "Waiting for Cloud Sync to copy the test version's settings..."
        i=0; while [ ! -f "$NEW/config.json" ] && [ $i -lt 90 ]; do sleep 2; i=$((i + 2)); done
    fi
    if [ ! -f "$OLD/config.json" ] || [ -f "$NEW/config.json" ]; then
        echo "Removing the old mpc-cloud test version..."
        sh "$OLD/uninstall.sh" -y
    else
        echo "Cloud Sync hasn't started yet. After it appears in Menu, remove the test version with this command: sh $OLD/uninstall.sh -y"
    fi
fi
echo "MPC Cloud Sync is installed. Press Menu and tap Cloud Sync. For the manual, go to https://mpccloudsync.joncas.me/."
FINISH
if grep -q 'acvs' "${GET_CGROUP:-/proc/self/cgroup}" 2>/dev/null && command -v systemd-run >/dev/null 2>&1; then
    case " $* " in *" -y "*) ;; *)
        printf 'The MPC restarts to load Cloud Sync. Save your project first. Continue? [y/N] '
        read -r a || a=
        case "$a" in y|Y|yes) ;; *) echo "Nothing was installed."; return 0 ;; esac ;;
    esac
    trap - EXIT
    echo "Installing. The MPC restarts in a few seconds. Then press Menu and tap Cloud Sync."
    systemd-run --quiet --collect --unit "mpccloudsync-install-$$" sh -c 'd=$1; shift; sh "$d/finish.sh" -y "$@"; rm -rf "$d"' sh "$W" "$@"
    return 0
fi
sh "$W/finish.sh" "$@"
}
main "$@"; exit
