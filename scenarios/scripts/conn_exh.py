import psycopg2
import time
import os
from datetime import datetime, timedelta

TIMEOUT = int(os.getenv("TIMEOUT"))

def create_idle_connections():
    conn_params = {
        "dbname": "pretix",
        "user": "pretix",
        "password": "pretix",
        "host": "10.90.137.229",
        "port": "5432"
    }
    start = datetime.now()
    connections = [] 

    while (start + timedelta(seconds=TIMEOUT) > datetime.now()):
        try:
            conn = psycopg2.connect(**conn_params)
            print(f"Connection established successfully")
            connections.append(conn)
        except Exception as e:
            print(f"Error creating connection: {str(e)}")
    for conn in connections: 
        print(f"Closed connection")
        conn.close()

create_idle_connections()