import os
import time
import socket
from datetime import datetime, timedelta
from threading import Thread

threads = []

TIMEOUT = int(os.getenv("TIMEOUT"))
hostname = "10.90.137.229"

def open_socket():
  start = datetime.now()
  print("Started")
  while(start + timedelta(seconds=TIMEOUT) > datetime.now()):
    try:
      sock = socket.socket(socket.AF_INET, socket.SOCK_STREAM)
      sock.settimeout(1)
      sock.connect((hostname, 8000))
      sock.send(b"my request")
      time.sleep(0.05)
    except Exception as e: 
      sock = socket.socket(socket.AF_INET, socket.SOCK_STREAM)
      sock.connect((hostname, 8000))
  sock.close()
  print("Closed")

for _ in range(100):
  thread = Thread(target = open_socket)
  thread.start()
  threads.append(thread)

for thread in threads:
  thread.join()
