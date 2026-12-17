#!/usr/bin/env bash
set -euo pipefail

# Grants the current user non-root access to /dev/uinput and /dev/input/event*
# so g502-xbox can run on your Linux desktop without sudo.

if [[ $EUID -ne 0 ]]; then
  echo "Please run with sudo: sudo $0"
  exit 1
fi

TARGET_USER="${SUDO_USER:-$USER}"
RULE_FILE="/etc/udev/rules.d/99-g502-xbox.rules"

echo "1. Ensuring uinput kernel module loads on boot..."
modprobe uinput || true
echo "uinput" > /etc/modules-load.d/uinput.conf

echo "2. Installing udev rule at ${RULE_FILE}..."
cat <<'EOF' > "${RULE_FILE}"
# Allow members of the 'input' group (and logged-in desktop users) to create virtual Xbox controllers via /dev/uinput
KERNEL=="uinput", MODE="0660", GROUP="input", TAG+="uaccess", OPTIONS+="static_node=uinput"
EOF

echo "3. Adding user '${TARGET_USER}' to the 'input' group..."
groupadd -f input
usermod -aG input "${TARGET_USER}"

echo "4. Reloading udev rules..."
udevadm control --reload-rules
udevadm trigger --subsystem-match=misc --attr-match=name=uinput || udevadm trigger

echo ""
echo "Done! Log out and log back in (or run 'newgrp input') for group membership to take effect."
echo "Then launch: ./g502-xbox"
