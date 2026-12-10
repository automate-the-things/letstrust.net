#!/usr/bin/env python3
"""Refuse network identifiers that must never appear in this repository.

This repository becomes the network's public site. Its coordinator spec
(rulings 1895, 1896) says: no internal host names, addresses, the ASN or
prefixes in any public file. The rule applies to every tracked text file
now, while the repository is still private, so nothing has to be cleaned up
on the day it is published.

What it refuses, on every line of every tracked text file:

  ipv4   an IPv4 address or prefix outside the documentation ranges
         (RFC 5737: 192.0.2.0/24, 198.51.100.0/24, 203.0.113.0/24),
         loopback (127.0.0.0/8) and 0.0.0.0
  ipv6   an IPv6 address or prefix outside the documentation range
         (RFC 3849: 2001:db8::/32), loopback (::1) and link-local (fe80::/10)
  asn    an AS number (AS64500, ASN 64500, AS 64500) outside the
         documentation ranges (RFC 5398: 64496-64511, 65536-65551)
  host   a host name under an internal-only suffix (.internal, .lan,
         .corp, .home.arpa), except the placeholder example.internal

Examples in documents use the documentation ranges above. A real value goes
in the private operations repository, never here.

Usage: public-content-check.py [file ...]   (default: every tracked file)
Exit status 1 when anything is refused, 2 on a usage or git error.
"""
import ipaddress
import re
import subprocess
import sys

IPV4 = re.compile(r"(?<![\w.])(\d{1,3}(?:\.\d{1,3}){3})(?:/(\d{1,2}))?(?![\w.]*\d)")
# Four or more colon-separated groups, or any group pair joined by '::'.
# A clock time (06:53 or 06:53:00) has at most three groups and no '::'.
IPV6 = re.compile(
    r"(?<![\w:])((?:[0-9A-Fa-f]{1,4}:){3,7}[0-9A-Fa-f]{1,4}"
    r"|(?:[0-9A-Fa-f]{1,4}:){0,6}[0-9A-Fa-f]{0,4}::(?:[0-9A-Fa-f]{1,4}(?::[0-9A-Fa-f]{1,4}){0,6})?)"
    r"(?:/(\d{1,3}))?(?![\w:])")
ASN = re.compile(r"\bAS(?:N)?[ :]?(\d{1,10})\b")
HOST = re.compile(r"\b((?:[A-Za-z0-9-]+\.)+(?:internal|lan|corp|home\.arpa))\b")

DOC_V4 = [ipaddress.ip_network(n) for n in
          ("192.0.2.0/24", "198.51.100.0/24", "203.0.113.0/24", "127.0.0.0/8", "0.0.0.0/32")]
DOC_V6 = [ipaddress.ip_network(n) for n in ("2001:db8::/32", "::1/128", "fe80::/10", "::/128")]
DOC_ASN = list(range(64496, 64512)) + list(range(65536, 65552))
HOST_ALLOW = {"example.internal"}


def _within(addr, prefixlen, allowed):
    try:
        net = ipaddress.ip_network(f"{addr}/{prefixlen}" if prefixlen else addr, strict=False)
    except ValueError:
        return None  # not an address at all (a version string, a ratio)
    return any(net.version == a.version and net.subnet_of(a) for a in allowed)


def scan_line(line):
    """Return a list of (kind, text) refused on one line."""
    found = []
    for m in IPV4.finditer(line):
        ok = _within(m.group(1), m.group(2), DOC_V4)
        if ok is False:
            found.append(("ipv4", m.group(0)))
    for m in IPV6.finditer(line):
        ok = _within(m.group(1), m.group(2), DOC_V6)
        if ok is False:
            found.append(("ipv6", m.group(0)))
    for m in ASN.finditer(line):
        if int(m.group(1)) not in DOC_ASN:
            found.append(("asn", m.group(0)))
    for m in HOST.finditer(line):
        if m.group(1).lower() not in HOST_ALLOW:
            found.append(("host", m.group(0)))
    return found


def tracked_files():
    out = subprocess.run(["git", "ls-files", "-z"], capture_output=True, check=True)
    return [p for p in out.stdout.decode("utf-8", "replace").split("\0") if p]


def main(argv):
    try:
        files = argv or tracked_files()
    except (OSError, subprocess.CalledProcessError) as e:
        print(f"public-content-check: cannot list tracked files: {e}", file=sys.stderr)
        return 2
    bad = 0
    for path in files:
        try:
            with open(path, "rb") as fh:
                data = fh.read()
        except OSError as e:
            print(f"public-content-check: {path}: {e}", file=sys.stderr)
            return 2
        if b"\0" in data:
            continue  # binary
        for lineno, line in enumerate(data.decode("utf-8", "replace").splitlines(), 1):
            for kind, text in scan_line(line):
                print(f"::error file={path},line={lineno}::{kind} not allowed in a public file: {text}")
                bad += 1
    if bad:
        print(f"{bad} refused value(s). Use the documentation ranges (RFC 5737, RFC 3849, "
              "RFC 5398) in examples; real values stay out of this repository.", file=sys.stderr)
        return 1
    print("public-content-check: no internal hosts, addresses, AS numbers or prefixes.")
    return 0


if __name__ == "__main__":
    sys.exit(main(sys.argv[1:]))
