#!/bin/sh
# MPC Cloud: remove the addin safely. Cloud-backed folders are downloaded and put back as plain folders first (this
# needs the network), then the addin's own uninstaller runs. Nothing is deleted from OneDrive.
#   sh /data/mpc-addins/mpc-cloud/uninstall-cloud.sh [-y]
D=$(cd "$(dirname "$0")" && pwd)
set -e
echo "Stopping the Cloud service..."
systemctl stop mpc-cloud 2>/dev/null || true
pkill -f "$D/mpc-cloudd" 2>/dev/null || true
sleep 1
echo "Bringing cloud-backed folders back to the MPC (downloads anything that is in the cloud only)..."
if ! "$D/mpc-cloudd" --dir "$D" --restore; then
    echo "Couldn't bring every folder back (see above). Nothing was removed; try again with the network up." >&2
    exit 1
fi
rm -f /data/mpc-addins/modeslot.d/mpc-cloud.slot
rmdir /data/mpc-addins/modeslot.d 2>/dev/null || true
rm -rf /run/openmpc-page/slots/mpc-cloud
echo "Removing the addin..."
exec sh "$D/uninstall.sh" "$@"
