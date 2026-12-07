import socket, struct, time, random
s = socket.create_connection(("localhost", 8000))
s.sendall(b"".join(b"I" + struct.pack(">ii", i, i % 1000) for i in range(100_000)))
t = time.time()
for _ in range(1000):
    a = random.randrange(100_000); b = a + random.randrange(100_000)
    s.sendall(b"Q" + struct.pack(">ii", a, b))
    s.recv(4)
print("1000 queries:", time.time() - t)