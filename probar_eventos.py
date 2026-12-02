#!/usr/bin/env python3
# Escuchar los eventos de Igor (/eventos) por WebSocket, sin
# librerías. La llave se lee de /Igor/config.local.json y nunca
# se imprime. Uso: python3 probar_eventos.py — y en OTRA
# terminal se hace la petición: el acuse debe aparecer aquí
# ANTES de que el curl de la petición devuelva la respuesta.
import base64
import json
import os
import socket
import struct
import sys
import time

cfg = json.load(open("/Igor/config.local.json"))
wskey = base64.b64encode(os.urandom(16)).decode()
s = socket.create_connection(("127.0.0.1", 8471), timeout=10)
req = (
    "GET /eventos HTTP/1.1\r\nHost: 127.0.0.1:8471\r\n"
    "Upgrade: websocket\r\nConnection: Upgrade\r\n"
    f"Sec-WebSocket-Key: {wskey}\r\nSec-WebSocket-Version: 13\r\n"
    f"X-Igor-Key: {cfg['api_key_esequiel']}\r\n\r\n"
)
s.sendall(req.encode())
buf = b""
while b"\r\n\r\n" not in buf:
    buf += s.recv(4096)
head, buf = buf.split(b"\r\n\r\n", 1)
if b"101" not in head.split(b"\r\n")[0]:
    print("El servidor no aceptó el WebSocket:")
    print(head.decode(errors="replace"))
    sys.exit(1)
# La espera de eventos no tiene reloj: el timeout era solo para
# conectar. Sin esto, la escucha moría a los 10 segundos.
s.settimeout(None)
print("Escuchando eventos de Igor (Ctrl+C para salir)...")


def leer(n):
    global buf
    while len(buf) < n:
        chunk = s.recv(4096)
        if not chunk:
            raise ConnectionError("conexión cerrada")
        buf += chunk
    out, buf = buf[:n], buf[n:]
    return out


try:
    while True:
        b1, b2 = leer(2)
        op = b1 & 0x0F
        lon = b2 & 0x7F
        if lon == 126:
            lon = struct.unpack(">H", leer(2))[0]
        elif lon == 127:
            lon = struct.unpack(">Q", leer(8))[0]
        datos = leer(lon) if lon else b""
        if op == 1:
            print(time.strftime("%H:%M:%S"), datos.decode("utf-8", errors="replace"), flush=True)
except KeyboardInterrupt:
    print("\nFin de la escucha.")
