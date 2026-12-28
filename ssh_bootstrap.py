#!/usr/bin/env python3
"""Bootstrap the freshly-flashed Armbian Orange Pi over SSH.

Goal: log in as root with the board's current password, skip the interactive
first-run wizard, set a known root password, create a sudo user, and report
the board's identity/network state.

Usage:
    BOARD_PASS=... ROOT_PW=... USER_PW=... python3 ssh_bootstrap.py <ip> [username]

Passwords come from the environment and are never printed.
"""
import os, sys, time, re
import paramiko

IP = sys.argv[1] if len(sys.argv) > 1 else None
USER = sys.argv[2] if len(sys.argv) > 2 else 'orangepi'
BOARD_PASS = os.environ.get('BOARD_PASS')
NEW_ROOT_PW = os.environ.get('ROOT_PW')
USER_PW = os.environ.get('USER_PW')

if not (IP and BOARD_PASS and NEW_ROOT_PW and USER_PW):
    print("usage: ssh_bootstrap.py <ip> [user], with BOARD_PASS, ROOT_PW and USER_PW set")
    sys.exit(2)

def run(c, cmd, timeout=60, data=None):
    print(f"\n--- EXEC: {cmd}")
    stdin, stdout, stderr = c.exec_command(cmd, timeout=timeout)
    if data is not None:  # secrets go over stdin, never in the command line
        stdin.write(data)
        stdin.channel.shutdown_write()
    out = stdout.read().decode('utf-8', 'replace')
    err = stderr.read().decode('utf-8', 'replace')
    print(out, end='')
    if err.strip():
        print("[stderr]", err, end='')
    return out, err

client = paramiko.SSHClient()
client.set_missing_host_key_policy(paramiko.AutoAddPolicy())
print(f"Connecting to root@{IP}")
client.connect(IP, port=22, username='root', password=BOARD_PASS,
               look_for_keys=False, allow_agent=False, timeout=25)

# 1. Skip the interactive first-run wizard by removing its marker.
run(client, "rm -f /root/.not_logged_in_yet; echo SKIP_MARKER_DONE")

# 2. Set a known root password.
run(client, "chpasswd", data=f"root:{NEW_ROOT_PW}\n")

# 3. Create a sudo user.
run(client, f"id -u {USER} >/dev/null 2>&1 || useradd -m -s /bin/bash -G sudo {USER}")
run(client, "chpasswd", data=f"{USER}:{USER_PW}\n")

# 4. Report identity + network.
run(client, "hostnamectl 2>/dev/null | head -6 || hostname")
run(client, "ip -4 addr show 2>/dev/null | grep -E 'inet ' ")
run(client, "ip route | head -5")
run(client, "systemctl is-enabled ssh sshd 2>/dev/null; systemctl is-active ssh sshd 2>/dev/null")

print("\n== DONE: user =", USER)
client.close()
