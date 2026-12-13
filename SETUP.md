# MPCCloudSync: setup

The release builds have a client ID built in: the "MPCCloudSync" app registered in the Joncas.net tenant
(600696af-e1cb-49f3-8ef9-fc5d5805404a), open to personal Microsoft accounts and any work or school tenant. You only
need this page to use your own registration instead (set `MPC_CLOUD_CLIENT_ID` when building, or `client_id` in
config.json). MPCCloudSync signs in to OneDrive through a Microsoft app registration. Nothing secret goes on the MPC: the MPC is a "public client", meaning it has an ID
but no password.

## 1. Register the app (about 5 minutes, in a browser)

Microsoft's guides for this:

- [Register an application](https://learn.microsoft.com/en-us/entra/identity-platform/quickstart-register-app)
- [Desktop app registration](https://learn.microsoft.com/en-us/entra/identity-platform/scenario-desktop-overview). The
  part you need is "Allow public client flows".
- [The device code flow](https://learn.microsoft.com/en-us/entra/identity-platform/v2-oauth2-device-code). This is the
  "enter this code" sign-in the MPC uses.

Steps:

1. In the Microsoft Entra admin center, go to **App registrations → New registration**.
   - Name: `MPCCloudSync`, or anything you like.
   - Supported account types: **Accounts in any organizational directory and personal Microsoft accounts**. This lets
     both your personal OneDrive and a work or school one sign in.
   - Redirect URI: leave it empty.
2. On the new app, open **Authentication**. Under **Advanced settings**, set **Allow public client flows** to **Yes**,
   then save. Without this, the device-code sign-in fails.
3. Open **API permissions → Add a permission → Microsoft Graph → Delegated permissions** and add:
   - `Files.ReadWrite`
   - `User.Read`
   - `offline_access`

   `openid` and `profile` are usually already there.
4. Copy the **Application (client) ID** from the app's Overview page.

**Work or school accounts (such as Syracuse University's):** the tenant may require an admin to approve the app
("Need admin approval"). It may also block device-code sign-in through Conditional Access. If sign-in on the MPC says
an admin has to approve the app, a tenant admin grants consent on the app's **API permissions** page. Personal accounts
need none of this.

## 2. Give the MPC the client ID

Pick one:

- **Build it in:** run `MPC_CLOUD_CLIENT_ID=<the id> ./build.sh`.
- **Or set it on the MPC:** with SSH (Developer Mode), create `/data/mpc-addins/mpccloudsync/config.json` containing
  `{"client_id": "<the id>"}`. If the file already exists, just add that one field. Then restart the service:

  ```
  systemctl restart mpccloudsync
  ```

## 3. Install and use

1. Install the zip for your MPC. Use `-mpc-aarch64` for Gen2 (Live III, One G2, Key G2) and `-mpc-armv7` for Gen1
   (Live/Live II, One, X, Key 61/37) and Force. You can install it with the Plugin Manager, the installer app, or by
   unzipping it and running `sh install.sh` on the MPC. MPC restarts.
2. **MENU → Cloud.**
   - The first time, it asks which drive should hold cloud files. This version uses **SD cards and external drives
     only** (USB drives, or an SSD you fitted yourself). The MPC's own internal drive isn't offered, and folders on it
     can't be synced.
   - Then sign in: scan the QR code with your phone and enter the code shown.
3. **+ Cloud folder** puts a OneDrive folder in the browser, under *your drive → Cloud → OneDrive → …*. Files download
   the first time MPC opens them, and anything you save there is uploaded.
4. **+ MPC folder** keeps one of your own folders on an SD card or external drive in the cloud. You choose how:
   - **Keep backed up:** the folder stays as it is, and changes are copied to *OneDrive → MPCCloudSync → \<this MPC> → …*.
   - **Cloud-backed:** the folder stays in the same place in the browser, but files you haven't opened for 30 days are
     removed from the MPC once they're safely in OneDrive. They download again when opened. You can change the 30 days
     in Settings, or per folder.

If a file changed both on the MPC and in OneDrive, both are kept. The MPC's version gets the name
`name (MPC conflict <date>).ext`.

**No MENU tile?** The tile needs MPC OS 3.10.1.12, the build the tile shim knows. On any other firmware, the Cloud
screen is at `http://<the MPC's address>:8791` on a phone or computer on the same network. It turns on by itself after
about 90 seconds. Syncing works either way.

**Tile missing on MPC OS 3.10.1?** MPC should add it to MENU by itself; this is not yet checked on a device. If it
doesn't:

1. Stop MPC: `systemctl stop acvs`.
2. Back up `/data/Settings/MPC/MPC.settings`.
3. Add `<VALUE name="ModeMenuPage2Slot13" val="Cloud"/>` next to the other `ModeMenu` entries. Use a page and slot
   that's free.
4. Start MPC: `systemctl start acvs`.

## 4. Removing it

Run this command first. It downloads everything a cloud-backed folder keeps only in the cloud, and puts those folders
back as plain folders. It then removes the addin.

```
sh /data/mpc-addins/mpccloudsync/uninstall-cloudsync.sh
```

Nothing is deleted from OneDrive.

## Where things are

| | |
|---|---|
| Settings, accounts (tokens, mode 600) | `/data/mpc-addins/mpccloudsync/config.json`, `accounts/` |
| Downloaded cloud files | `<storage drive>/.mpccloudsync/roots/<id>/files` |
| A cloud-backed folder's files | `<its drive>/.mpccloudsync/roots/<id>/files`. Plain files, readable even with the service stopped. |
| Log | `journalctl -u mpccloudsync` |
| The tile | `modeslot.so` (the mode slot shim) and `/data/mpc-addins/modeslot.d/mpccloudsync.slot` |
