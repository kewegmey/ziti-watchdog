#!/bin/sh
set -e

# Reload systemd and enable the service on first install.
if [ "$1" = "configure" ] || [ "$1" = "1" ]; then
    systemctl daemon-reload || true
    echo "ziti-watchdog installed."
    echo "To enable and start the service:"
    echo "  1. Place an enrolled identity at /etc/ziti-watchdog/identity.json"
    echo "  2. Edit /etc/ziti-watchdog/config.yaml"
    echo "  3. systemctl enable --now ziti-watchdog"
fi
