#!/bin/sh
set -e

# Stop and disable the service before package removal.
if systemctl is-active --quiet ziti-watchdog 2>/dev/null; then
    systemctl stop ziti-watchdog || true
fi
if systemctl is-enabled --quiet ziti-watchdog 2>/dev/null; then
    systemctl disable ziti-watchdog || true
fi
systemctl daemon-reload || true
