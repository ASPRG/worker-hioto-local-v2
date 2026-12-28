#!/usr/bin/env python3
"""Configure Pi-hole v6 on the Pi: upstream DNS + web password, then verify."""
import os, shlex, sys, paramiko
try:
    sys.stdout.reconfigure(encoding='utf-8', errors='replace')
    sys.stderr.reconfigure(encoding='utf-8', errors='replace')
except Exception:
    pass
ip = sys.argv[1]
pw = os.environ.get('BOARD_PASS')
webpw = os.environ.get('PIHOLE_WEB_PASS')
if not (pw and webpw):
    sys.exit('usage: pihole_configure.py <ip>, with BOARD_PASS and PIHOLE_WEB_PASS set')

def run(c, cmd, label=None):
    print('=== ' + (label or cmd))
    stdin, stdout, stderr = c.exec_command(cmd, timeout=120)
    out = stdout.read().decode('utf-8', 'replace')
    err = stderr.read().decode('utf-8', 'replace')
    print(out, end='')
    if err.strip():
        print('[stderr]', err, end='')

c = paramiko.SSHClient()
c.set_missing_host_key_policy(paramiko.AutoAddPolicy())
c.connect(ip, username='root', password=pw, look_for_keys=False, allow_agent=False, timeout=20)

# 1. Set upstream DNS servers (Cloudflare)
run(c, 'pihole-FTL --config dns.upstreams \'["1.1.1.1", "1.0.0.1"]\'')
# 2. Set web admin password
run(c, 'pihole setpassword ' + shlex.quote(webpw) + ' < /dev/null', label='pihole setpassword ***')
# 3. Verify upstreams
run(c, 'pihole-FTL --config dns.upstreams')
# 4. Status
run(c, 'pihole status')
c.close()
print('\nWeb password set.')
