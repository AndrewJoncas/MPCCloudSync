#!/bin/sh
# MPC Cloud Sync: remove the addin safely. Cloud-backed folders are downloaded and put back as plain folders first (this
# needs the network), then the addin's own uninstaller runs. Nothing is deleted from OneDrive.
#   sh /data/mpc-addins/mpccloudsync/uninstall-cloudsync.sh [-y]
D=$(cd "$(dirname "$0")" && pwd)
set -e
echo "Stopping the Cloud Sync service..."
systemctl stop mpccloudsync 2>/dev/null || true
pkill -f "$D/mpccloudsyncd" 2>/dev/null || true
sleep 1
echo "Bringing cloud-backed folders back to the MPC (downloads anything that is in the cloud only)..."
if ! "$D/mpccloudsyncd" --dir "$D" --restore; then
    echo "Couldn't bring every folder back (see above). Nothing was removed; try again with the network up." >&2
    exit 1
fi
# sign-ins and settings go too: nothing of the add-in's is left on the MPC
rm -rf "$D/accounts" "$D/config.json" "$D"/*.json.tmp 2>/dev/null
rm -f /data/mpc-addins/modeslot.d/mpccloudsync.slot
rmdir /data/mpc-addins/modeslot.d 2>/dev/null || true
rm -rf /run/openmpc-page/slots/mpccloudsync
echo "Removing the addin..."
exec sh "$D/uninstall.sh" "$@"
