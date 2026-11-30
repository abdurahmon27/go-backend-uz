#!/usr/bin/env python3
"""GB-9.01: ikki psql seansi (A va B) — FOR UPDATE SKIP LOCKED. GB-5.08'ning sessions.py'idan.
Ishlatish (compose papkasida): python3 _video/sessions.py
Har seans: docker compose exec -T db psql (Postgres'ga alohida ulanish). Buyruqdan keyin \\echo belgisi yuboriladi:
chiqish shu belgigacha oʻqiladi. Kutadigan buyruq (qulf) uchun javob 2 s ichida kelmasligi tekshiriladi."""
import os, select, subprocess, sys, time

class Sess:
    def __init__(self, name):
        self.name, self.n, self.buf, self.mark = name, 0, "", None
        self.p = subprocess.Popen(["docker", "compose", "exec", "-T", "db", "psql"], stdin=subprocess.PIPE,
                                  stdout=subprocess.PIPE, stderr=subprocess.STDOUT, text=True, bufsize=0)

    def send(self, sql):
        self.n += 1
        self.mark = f"@@{self.name}{self.n}"
        self.p.stdin.write(sql + "\n\\echo " + self.mark + "\n")
        self.p.stdin.flush()

    def _pull(self, timeout):
        r, _, _ = select.select([self.p.stdout], [], [], timeout)
        if r:
            self.buf += os.read(self.p.stdout.fileno(), 65536).decode()

    def done(self):
        return self.mark in self.buf

    def result(self, timeout=15):
        end = time.time() + timeout
        while not self.done() and time.time() < end:
            self._pull(0.2)
        if not self.done():
            raise SystemExit(f"{self.name}: javob kelmadi")
        out, _, rest = self.buf.partition(self.mark)
        self.buf = rest.lstrip("\n")
        return out.strip("\n")

    def waits(self, secs=2.0):
        end = time.time() + secs
        while time.time() < end:
            self._pull(0.2)
            if self.done():
                return False
        return True

def step(s, sql):
    s.send(sql)
    out = s.result()
    print(f"[{s.name}] {sql}\n{out}\n")

def waiting(s, sql):
    s.send(sql)
    w = s.waits()
    print(f"[{s.name}] {sql}\n(2 soniya javob yoʻq: kutyapti = {w})\n")
    if not w:
        raise SystemExit("buyruq kutishi kerak edi")

SKIP = "SELECT id FROM jobs ORDER BY id LIMIT 1 FOR UPDATE SKIP LOCKED;"
WAIT = "SELECT id FROM jobs ORDER BY id LIMIT 1 FOR UPDATE;"

a, b = Sess("A"), Sess("B")
step(a, "BEGIN;")
step(a, SKIP)
step(b, "BEGIN;")
step(b, SKIP)
step(b, "ROLLBACK;")
print("--- README: SKIP LOCKED'siz (faqat FOR UPDATE) B kutadi (GB-5.08)\n")
step(b, "BEGIN;")
waiting(b, WAIT)
step(a, "ROLLBACK;")
out = b.result()
print(f"[B] (kutgan SELECT'ning javobi, A ROLLBACK qilgach)\n{out}\n")
step(b, "ROLLBACK;")
for s in (a, b):
    s.p.stdin.close(); s.p.wait(timeout=10)
