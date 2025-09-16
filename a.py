import socket, time

HOST, PORT = "127.0.0.1", 8000
NUM_CONN = 6 

def main():
    conns = []
    try:
        for i in range(NUM_CONN):
            s = socket.socket(socket.AF_INET, socket.SOCK_STREAM)
            s.connect((HOST, PORT))
            conns.append(s)
            print(f"[{i}] connected")

        # send something on each without closing
        for i, s in enumerate(conns):
            s.sendall(f"hello from conn {i}\n".encode())
            print(f"[{i}] sent")

        # keep them open
        print("All connections open. Press Ctrl+C to exit.")
        while True:
            time.sleep(60)
    except KeyboardInterrupt:
        pass
    finally:
        for i, s in enumerate(conns):
            try:
                s.close()
                print(f"[{i}] closed")
            except Exception:
                pass

if __name__ == "__main__":
    main()
