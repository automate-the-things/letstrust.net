"""Tests for scripts/public-content-check.py. Run: python3 -I scripts/testdata/public-content-check-tests.py

The refused values are assembled at run time, so this file never holds one
literally and passes the check it tests.
"""
import importlib.util
import pathlib
import sys

HERE = pathlib.Path(__file__).resolve().parent
spec = importlib.util.spec_from_file_location("pcc", HERE.parent / "public-content-check.py")
pcc = importlib.util.module_from_spec(spec)
spec.loader.exec_module(pcc)

D = "."
C = ":"


def kinds(line):
    return [k for k, _ in pcc.scan_line(line)]


REFUSED = [
    ("ipv4", "relay at " + D.join(["10", "1", "2", "3"])),
    ("ipv4", "prefix " + D.join(["100", "64", "0", "0"]) + "/10 is used"),
    ("ipv4", "public " + D.join(["8", "8", "8", "8"])),
    ("ipv6", "block " + C.join(["2602", "f", ""]) + C + "/36"),
    ("ipv6", "node " + C.join(["2a01", "4f8", "1", "2", "3", "4", "5", "6"])),
    ("asn", "we announce from " + "AS" + "13335"),
    ("asn", "ASN " + "396982"),
    ("host", "ssh to gw1" + D + "corp" + D + "internal"),
    ("host", "nas" + D + "lan is down"),
    ("host", "printer" + D + "local answers"),
    ("host", "build" + D + "example" + D + "internal"),
    ("host", "db" + D + "intranet"),
]

ALLOWED = [
    "example 192.0.2.10 and 198.51.100.0/24 and 203.0.113.5",
    "loopback 127.0.0.1, any 0.0.0.0",
    "v6 example 2001:db8::/32 and 2001:db8:1::5, loopback ::1, fe80::1",
    "example AS64500 and ASN 65550",
    "a word ending a sentence. Local and private use",
    "a release v1.84.1 and a time 06:53:00Z and 12:30",
    "RFC 5737, RFC 3849 and RFC 5398",
    "a ratio 3:4 and a version 1.2.3",
]


def main():
    failed = 0
    for want, line in REFUSED:
        got = kinds(line)
        if want not in got:
            print(f"FAIL: expected {want} refused in {line!r}, got {got}")
            failed += 1
    for line in ALLOWED:
        got = kinds(line)
        if got:
            print(f"FAIL: expected nothing refused in {line!r}, got {got}")
            failed += 1
    total = len(REFUSED) + len(ALLOWED)
    print(f"{total - failed}/{total} passed")
    return 1 if failed else 0


if __name__ == "__main__":
    sys.exit(main())
