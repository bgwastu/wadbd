# v8.1 - Reliability
- The watchdog now judges adbd by whether it is listening on the configured port, and restarts it with backoff when it is not. It no longer trusts init.svc.adbd, which some ROMs leave stale.
- The boot service restarts the daemon if it exits.
- A daemon started from a terminal or the WebUI is detached, so restarting adbd cannot hang it up.
- A restarted daemon keeps a healthy adbd (and its sessions) and respects a manual "wadbd off".
- The daemon writes a log to /data/adb/wadbd/wadbd.log (timestamps in UTC).
- CLI and WebUI report when wireless ADB is enabled but nothing is listening.

# v8.0 - Native Supervisor Rewrite
- Replaced shell script architecture with high-performance native ARM64 supervisor daemon.
- Supervised adbd lifecycle: automatically revives adbd if terminated by OS, LMK, or USB disconnects.
- Fixed FunctionFS spin loop: pauses FunctionFS USB thread when wireless ADB is active, eliminating 1s wakeups and battery drain.
- Added Xiaomi HyperOS immunity: sets persist.adb.tls_server.enable to prevent OEM stop adbd triggers.
- Atomic dual-stack firewall: dedicated WADBD_INPUT and WADBD6_INPUT chains with atomic xtables lock wait.
- Closed IPv6 blindspot: full filtering for both IPv4 and IPv6 traffic.
- Kernel Netlink listener: dynamically adapts firewall rules on network interface and IP changes without polling.
- Aggressive TCP keepalive tuning: prunes dead/zombie sockets in 90 seconds instead of 2 hours.
- Single-call JSON status API: modernized WebUI performance from 7 parallel su forks to <30ms single response.
- In-memory RSA key fingerprinting: instant native SHA-256 fingerprint generation.

# v7.2
- Optimize connection monitor to drastically reduce battery and CPU overhead.
- Replace multi-process shell pipeline with a single-pass awk stream parser.
- Fix peer address parsing column index in ss output.
- Implement adaptive sleep intervals (15s cadence) to eliminate timer wakeups.
- Terminate monitor daemon cleanly when connection notifications are disabled.

# v7.1
- Allow the RSA bypass toggle on locked production builds when resetprop is available.
- Show each authorized key's full SHA-256 fingerprint without its user or host comment.
- Show only connection addresses permitted by the configured network bindings.

# v7.0
- Removed the companion APK requirement; controls and connection alerts run through the module WebUI and shell.
- Restored shell-owned wireless ADB connection notifications with an on/off setting.
- Added a guarded option to disable ADB RSA authentication on supported unlocked or debuggable builds.
- Rebuilt the WebUI and simplified the README and module name.
- Preserved interface, subnet, VPN tunnel, boot, and authorized-key controls.

# v6.0
- Native Material 3 Android App embedded directly into the module zip (system/priv-app/Wadbd/)
- Full Material You dynamic theming, LargeTopAppBar with collapsible scrolling, and edge-to-edge layout
- RSA Key Manager: Manage authorized keys, manual import, and pending/unauthorized connection interceptor
- Active sessions dashboard with client identity correlation, full-width display, and bottom Disconnect action
- Real-time active connection notifications with interactive Disconnect button and auto-dismissal
- Quick Settings Tile to toggle Wireless ADB directly from Android status bar
- Cleaned module metadata (author: bgwastu) and removed standalone APK from GitHub releases

# v5.9
- Associate active connection sessions with authorized RSA key identities (e.g. user@laptop)
- Display key identity as headline title with remote IP and port as subtitle description
- Embed key identity in real-time notification alerts
- Package companion APK strictly inside Magisk/KSU module ZIP (no standalone release APK)

# v5.8
- Fix SegmentedButton squishing with 50/50 flex weight and remove overlapping icons
- Remove FAB covering content and embed Import Key into list header row
- Center empty state texts across Authorized and Pending tabs

# v5.7
- Replace full-width tab bar with Material 3 SingleChoiceSegmentedButtonRow
- Redesign active session card: spacious layout, full-width IP display, port pill badge, and full-width bottom Disconnect button
- Streamline hero card labels to 'Enabled' and 'Disabled' with clean port subtitle
- Center all empty-state messages horizontally across Keys screens

# v5.5
- Redesign Network screen: replace awkward chips with AOSP Settings-style preference rows
- Consolidate VPN / Tailscale preset into dynamic tunnel wildcard (`tun+`)
- Remove redundant 100.64.0.0/10 rule in favor of interface-based tunnel matching
- Add clean custom CIDR input dialog and firewall reset action

# v5.4
- Redesign UI to AOSP / Material 3 Settings specifications
- Add LargeTopAppBar with collapsible scroll behavior and edge-to-edge layout
- Add rounded preference groups with icon containers and dividers
- Add hero master toggle card for wireless debugging
- Enhance RSA key manager and unauthorized attempt approval workflow

# v5.2
- Add real-time active ADB connection alerts (Android system notification when clients connect)
- Add background session monitor daemon (`wadbd-monitor`)
- Automatic client IP display and multi-session tracking in notifications
- Automatic notification dismissal upon client disconnection
- Add `wadbd notify [on|off|status]` CLI command
- Add active connection inspection to `wadbd status`

# v5.1
- Add subnet/CIDR binding support (e.g. 100.64.0.0/10, 192.168.1.0/24 via iptables -s)
- Add wildcard interface binding (tun+ via iptables -i) for dynamic VPN allocation
- Add presets: 'wadbd bind tailscale' and 'wadbd bind mesh'
- Fix persistent configuration paths in WebUI (/data/adb/wadbd)
- Fix WebUI boot toggle overwriting service.sh
- Add mesh & tun+ presets and interface tagging to WebUI
- Add authorized key management to WebUI and CLI

# v5.0
- Add per-interface iptables binding
- Add boot persistence via enable_on_boot flag
