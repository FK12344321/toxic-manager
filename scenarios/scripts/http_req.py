import requests 
import os
from datetime import datetime, timedelta

TIMEOUT = int(os.getenv("TIMEOUT"))

start = datetime.now()

while (start + timedelta(seconds=TIMEOUT) > datetime.now()):
    requests.get("http://10.90.137.229:8000/")
