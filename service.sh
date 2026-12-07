#!/system/bin/sh
# WADBD boot service — launches the native supervisor daemon and keeps it running.

MODDIR=${0%/*}
WADBD_BIN="$MODDIR/system/bin/wadbd"
LOG_FILE="/data/adb/wadbd/wadbd.log"

# Wireless ADB depends on the daemon, so restart it whenever it exits.
supervise() {
    trap '' HUP
    delay=5
    while [ -x "$WADBD_BIN" ] && [ ! -f "$MODDIR/disable" ] && [ ! -f "$MODDIR/remove" ]; do
        started=$(date +%s)
        "$WADBD_BIN" daemon
        status=$?
        # A daemon that ran for a while earns a quick restart; a crash loop backs off.
        [ $(($(date +%s) - started)) -ge 60 ] && delay=5
        # Status 3: another daemon (started by the CLI) is already running.
        if [ "$status" -ne 3 ]; then
            echo "$(date -u '+%Y/%m/%d %H:%M:%S') [service] daemon exited with status $status, restarting in ${delay}s" >> "$LOG_FILE"
        fi
        sleep "$delay"
        delay=$((delay * 2))
        [ "$delay" -gt 60 ] && delay=60
    done
}

# Wait for full boot completion
while [ "$(getprop sys.boot_completed)" != "1" ]; do
    sleep 2
done

# Settle time for UsbDeviceManager and init USB state machine
sleep 3

supervise </dev/null >/dev/null 2>&1 &
