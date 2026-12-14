# MPC Cloud Sync: building it yourself

To install and use MPC Cloud Sync, follow the setup guide at **https://mpccloudsync.joncas.me/setup.html**. This page is
for building it from source, with your own Microsoft and Google app registrations if you want them.

The release builds have both registrations built in:

| | ID | Owner |
|---|---|---|
| Microsoft | `600696af-e1cb-49f3-8ef9-fc5d5805404a` ("MPC Cloud Sync", any work or school tenant and personal accounts) | Joncas.net tenant, publisher domain joncas.me |
| Google | in the release binaries ("MPC Cloud Sync", External, `drive.file`) | Google Cloud project `mpccloudsync-joncas` (mpccloudsync@joncas.me), in production |

Both are "public clients": the MPC holds an ID but no password. Google issues a client secret to
"TVs and Limited Input devices" clients as well, which it doesn't treat as confidential on a device. Even so, it isn't
committed to this repository: pass it when building.

## Build

Needs Go 1.24, `arm-linux-gnueabihf-gcc` and `aarch64-linux-gnu-gcc` (for the C helper and the shim), and a checkout
of [open-mpc/mpc-vst-plugins](https://github.com/open-mpc/mpc-vst-plugins) for its add-in packaging tools.

```
MPC_VST=/path/to/mpc-vst-plugins \
MPCCLOUDSYNC_MS_CLIENT_ID=...          # default: the release registration above
MPCCLOUDSYNC_GOOGLE_CLIENT_ID=... \
MPCCLOUDSYNC_GOOGLE_CLIENT_SECRET=... \
  ./build.sh 1.2.10
```

This writes `dist/MPCCloudSync-<version>-mpc-armv7.zip` (first-generation MPCs) and `...-mpc-aarch64.zip`
(second generation). Tests: `go test -race ./...` (the FUSE tests need root and `/dev/fuse`).

On an MPC, `client_id`, `google_client_id` and `google_client_secret` in
`/data/mpc-addins/mpccloudsync/config.json` override the built-in IDs. Restart with `systemctl restart mpccloudsync`.

## Your own Microsoft registration

Microsoft's guides: [Register an application](https://learn.microsoft.com/en-us/entra/identity-platform/quickstart-register-app)
and [the device code flow](https://learn.microsoft.com/en-us/entra/identity-platform/v2-oauth2-device-code).

1. In the Microsoft Entra admin center: **App registrations → New registration**.
   - Supported account types: **Any Entra ID tenant + personal Microsoft accounts**.
   - Redirect URI: none.
2. **Authentication → Settings**: turn on **Allow public client flows**. The QR-code sign-in fails without it.
3. **API permissions → Add a permission → Microsoft Graph → Delegated**: `Files.ReadWrite`, `User.Read` and
   `offline_access`.
4. Copy the **Application (client) ID** from **Overview**.

Users in other organizations can't approve a new multi-tenant app from an unverified publisher themselves: their admin
has to, or the publisher has to be verified through the Microsoft AI Cloud Partner Program. Personal accounts aren't
affected.

## Your own Google registration

Google's guide: [OAuth 2.0 for TV and limited-input device applications](https://developers.google.com/identity/protocols/oauth2/limited-input-device).

1. In the Google Cloud console, create a project and enable the **Google Drive API**.
2. **Google Auth Platform**: set up branding (app name, support email, home page and privacy policy links), audience
   **External**, and publish it to **In production**. In Testing, sign-ins expire after 7 days.
3. **Data Access**: add the `.../auth/drive.file` scope. It isn't a sensitive scope, so the app needs no scope review.
4. **Clients → Create client → TVs and Limited Input devices**. Copy its client ID and secret.

The device flow only allows `drive.file`, `drive.appdata` and the sign-in scopes, so with Google, MPC Cloud Sync works
with the files it creates: MPC folders, under `MPCCloudSync/<device>/` in the user's Drive.
