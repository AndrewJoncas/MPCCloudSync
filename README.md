# MPC Cloud Sync

OneDrive and Google Drive on a standalone Akai MPC, as a startup add-in with its own **Cloud Sync** tile in MENU.

**Website, setup and user manual: https://mpccloudsync.joncas.me** · [Download](https://github.com/AndrewJoncas/MPCCloudSync/releases/latest) · [Privacy policy](https://mpccloudsync.joncas.me/privacy.html)

**Install:** on the MPC, over SSH as root (the installer is fetched with its certificate checked):

```
H=mpccloudsync.joncas.me; printf 'GET /get.sh HTTP/1.0\r\nHost: %s\r\n\r\n' $H | openssl s_client -quiet -verify_return_error -verify_hostname $H -connect $H:443 -servername $H 2>/dev/null | sed '1,/^\r$/d' > /tmp/get.sh; if head -1 /tmp/get.sh | grep -q '^#!/bin/sh'; then sh /tmp/get.sh; else echo "Couldn't download the installer over a checked connection; nothing was installed."; fi
```

Or type this in MENU > Developer on the MPC (short, but BusyBox `wget` doesn't check the certificate; the download it
fetches is still checked against its SHA-256):

```
wget -qO- mpccloudsync.joncas.me/i | sh
```

- **Cloud folders in the browser (OneDrive).** Pick OneDrive folders. They show up in the MPC's normal browser
  (*SD card or USB drive → Cloud → OneDrive → …*). Every file is listed, but nothing downloads until MPC opens it.
- **MPC folders kept in the cloud (OneDrive or Google Drive),** chosen per folder:
  - **Keep backed up:** the folder stays as it is, and changes are copied up as they happen.
  - **Cloud-backed:** the folder stays in the same place, but files not opened for N days (30 by default) leave the MPC
    once they're safely in the cloud. They come back the moment they're opened.
- **Sign-in with a QR code.** No typing on the MPC. Personal, work and school Microsoft accounts and any Google account,
  several at once.
- **Conflicts keep both.** The MPC's version is saved as `name (MPC conflict <date>).ext`.
- **MPC OS 3.10.1 only,** the version with app tiles in MENU. The installer checks the MPC's build and refuses any other,
  and on any other build the service doesn't start.
- **Update check and install count.** Once a day it asks the website for the newest version number and says so on
  the MPC when there's a newer one (`docs/latest.json`). It also posts a random install number, the version and the CPU
  to a Google Form whose Sheet counts installs per version. Nothing else is sent. On by default; one switch in Settings
  turns both off.
- **SD cards and USB drives only.** The MPC's internal drive is never used.

Google Drive is limited to MPC folders because Google's device sign-in only allows the `drive.file` scope (the app sees
only files it created), so folders already in someone's Drive can't be listed.

Building your own with your own app registrations: **[SETUP.md](SETUP.md)**. License: MIT.

## How it fits on the MPC

```
MPC process ── LD_PRELOAD modeslot.so (open-mpc's mode slot shim, multi-tile)
   │             ├─ MENU tile "Cloud Sync" in a free mode slot (0x2090/0x2092/0x2099)
   │             ├─ page: /run/openmpc-page/slots/mpccloudsync/frame.png  ◀── drawn by mpccloudsyncd
   │             ├─ touches ──▶ /run/openmpc-page/slots/mpccloudsync/input.sock
   │             └─ at start: runs mpccloudsync-start.sh ──▶ systemd-run --unit=mpccloudsync mpccloudsyncd
   └─ browser ── <drive>/Cloud/OneDrive/<folder>   (FUSE, served by mpccloudsyncd)
                 <drive>/Projects                   (cloud-backed: FUSE over the same path)

mpccloudsyncd (Go, static)
   accounts ── device-code sign-in (Microsoft, Google), tokens; change feeds (Graph root delta, Drive changes) every 60 s
   folders  ── index + local copies; downloads on open (resumable, checked with QuickXorHash or MD5); uploads after a
               quiet period (OneDrive: PUT or upload session, If-Match; Drive: multipart or resumable, version check); deletes/moves/mkdirs; free-up; conflicts
   UI       ── 1280×800 frames for the tile, and its touches
   helper   ── mpccloudsync-nsmount: mounts inside MPC's own mount namespace when MPC can't see a mount (Gen2)
```

## Repository

| Path | What |
|---|---|
| `cmd/mpccloudsyncd` | the daemon (`go run -tags demo ./cmd/mpccloudsyncd --demo` runs it against a built-in fake OneDrive, with the screens in a browser at localhost:8791; release builds leave the demo out) |
| `internal/msauth` | device code flow, token refresh |
| `internal/onedrive` | Microsoft Graph client: items, children, root delta, ranged downloads, uploads, mkdir, move, delete |
| `internal/qxhash` | QuickXorHash (OneDrive's content hash) |
| `internal/vault` | one synced folder: index, local copies, FUSE file system, push/pull, conflicts, free-up, backup scanning |
| `internal/app` | accounts, folders, mounts, drives, settings: what the UI drives |
| `internal/device` | the MPC's drives, MPC's pid and mount namespace, FUSE |
| `internal/ui` | the tile's screens |
| `internal/web` | the screens in a browser, for `--demo` only |
| `internal/firmware` | which MPC builds are supported (the shim's profiles, by build-id) |
| `internal/fakegraph` | an in-memory stand-in for Microsoft sign-in and OneDrive (tests and `--demo`) |
| `helper/nsmount.c` | the namespace mount helper |
| `shim/` | the mode slot shim, vendored from open-mpc/plugin-manager with two changes: several tiles from one shim, and another addin's `page.png` no longer taken for the Plugin Manager's |
| `upstream/` | those two changes as patches for open-mpc/plugin-manager, to apply in order (`git am upstream/*.patch`) |
| `packaging/` | addin manifest, tile registration, start and uninstall scripts |

## Build

```
MPCCLOUDSYNC_MS_CLIENT_ID=<Microsoft app id> \
MPCCLOUDSYNC_GOOGLE_CLIENT_ID=<Google client id> MPCCLOUDSYNC_GOOGLE_CLIENT_SECRET=<Google client secret> \
MPC_VST=../mpc-vst-plugins ./build.sh 1.2.3
```

This makes `dist/MPCCloudSync-1.2.3-mpc-armv7.zip` (Gen1 MPC, Force) and `-mpc-aarch64.zip` (Gen2). It also writes `docs/get.sh`, the one-line installer, with this version's checksums (and the same script as `docs/i`, the short address). Both zips are packaged and
checked with open-mpc's `tools/release_addin.py` and `tools/catalog_check.py`, so they're catalog-ready. Go dependencies
are vendored.

## Tests (all offline)

```
go test -race ./...                                          # host: includes real FUSE mounts (root, /dev/fuse)
GOARCH=arm GOARM=7 go test -exec qemu-arm-static ./internal/...   # 32-bit ARM (Gen1, Force)
GOARCH=arm64 go test -exec qemu-aarch64-static ./internal/...     # Gen2
shim/test.sh                                                 # the shim's hooks on both architectures
SHOTS=/tmp/shots go test -run TestScreens ./internal/ui/     # every screen as a PNG
```

What the tests cover:

- **Provider:** sign-in (pending, declined, no app ID), refresh after expiry, throttling retries, paging, uploads
  (small, sessions, If-Match, conflicts), ranged downloads, delta and resets, bad names.
- **Folders, through a real FUSE mount:** listing without downloading; download on open; new, edited and renamed
  files; the save-to-temp-then-rename pattern (it keeps the OneDrive item, so its version history continues); deletes;
  changes made in the cloud; both-sides conflicts; free-up and re-download; the index surviving a restart; backup
  folders (never touched locally, re-uploaded if deleted in the cloud); cloud-backed adopt and free-up; offline then
  recovery.
- **App:** first run, sign-in, a cloud folder, a converted working folder, a backup folder, a restart (remounts, and
  changes made while it was stopped arrive), bringing a cloud-backed folder back, folders waiting for their drive, and
  uninstalling offline (nothing downloaded, cloud-only files listed, unsent edits kept).
- **Namespace helper:** a fake "MPC" in a private mount namespace sees the mount, and nothing leaks into ours.
- **Shim:** two tiles' names, registrations, MENU list, icons, pages, frames and touches; switching between them; slot
  files; two copies loaded together.

## Tested on hardware

- **MPC One (first generation, MPC OS 3.10.1):** the install, the Cloud Sync tile in MENU, QR sign-in, OneDrive cloud
  folders in the browser and MPC folders.
- **Not yet tried on a device:** second-generation MPCs (Live III and others) and the Force, and Google Drive sign-in.
  They pass the same tests in emulation.

## Limits

- **SD cards and external drives only.** Cloud files, the Cloud folder and synced folders never touch the MPC's own
  storage: Akai's partitions under `/media` (`az01-*`, `acvs-*`, internal storage included), the Gen2 NVMe, `/sdcard`
  and `/data`. That storage isn't offered, can't be chosen, and a folder set up there by an earlier build waits,
  untouched. An SSD you fitted yourself in a Live or X counts as an external drive.
- Google Drive is for MPC folders only: Google's device sign-in only grants access to files the app created itself, so
  folders already in someone's Drive can't be shown in the browser. OneDrive does both.
- A whole file downloads when opened; there's no streaming. Downloads are resumable and their content is checked.
- MPC OS 3.10.1 only: the builds the shim has profiles for (Gen1 MPC, Force, Gen2 3.10.1.12).
- Folders only. Names OneDrive refuses (`" * : < > ? / \ |`, trailing dots) are listed as "can't sync" until renamed.
