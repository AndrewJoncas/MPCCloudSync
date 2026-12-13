# Third-party software in MPCCloudSync

| Component | Licence | Use |
|---|---|---|
| [go-fuse](https://github.com/hanwen/go-fuse) v2.7.2 | BSD-3-Clause | the FUSE file system behind cloud folders |
| [fsnotify](https://github.com/fsnotify/fsnotify) v1.8.0 | BSD-3-Clause | watching backed-up folders |
| [golang.org/x/sys](https://go.googlesource.com/sys), [x/image](https://go.googlesource.com/image), [x/text](https://go.googlesource.com/text) | BSD-3-Clause | system calls, drawing the tile, font loading |
| [rsc.io/qr](https://github.com/rsc/qr) | BSD-3-Clause | the sign-in QR code |
| Titillium Web (Accademia di Belle Arti di Urbino) | SIL Open Font License 1.1 (`internal/ui/fonts/OFL-TitilliumWeb.txt`) | the tile's text, built into `mpccloudsyncd` |
| Mode slot shim, from [open-mpc/plugin-manager](https://github.com/open-mpc/plugin-manager) | MIT (`shim/LICENSE`) | `modeslot.so`, the MENU tile |
| QuickXorHash test vectors, from [rclone](https://github.com/rclone/rclone) | MIT | `internal/qxhash` tests only |

The Go dependencies' sources are in `vendor/`, each with its own licence file.
