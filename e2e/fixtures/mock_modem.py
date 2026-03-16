#!/usr/bin/env python3
"""
Mock Quectel Modem Server
Simulates AT command responses for E2E testing
"""

import socket
import threading
import time
import sys

AT_RESPONSES = {
    "AT": "OK",
    "AT+CSQ": "+CSQ: 25,99\r\nOK",
    "AT+QTEMP": "+QTEMP: 45\r\nOK",
    "ATI": "Quectel\r\nRM520N-GL\r\nRevision: RM520NGLAAR03A03M4G\r\nOK",
    "AT+CGMI": "Quectel\r\nOK",
    "AT+CGMM": "RM520N-GL\r\nOK",
    "AT+CGMR": "RM520NGLAAR03A03M4G\r\nOK",
    "AT+CGSN": "867123456789012\r\nOK",
    "AT+CREG?": "+CREG: 0,1\r\nOK",
    "AT+CGACT?": "+CGACT: 1,1\r\nOK",
    'AT+QENG="servingcell"': '+QENG: "servingcell","NOCONN","NR5G-SA","n78",632048,99,119,0,1,624192,63,6,0\r\nOK',
    'AT+QENG="neighbourcell"': '+QENG: "neighbourcell","NR5G","n78",632000,201,-85,-12,64\r\nOK',
    "AT+CFUN=1": "OK",
    "AT+CFUN=0": "OK",
    "AT+CFUN=1,1": "OK",
    "AT+CMGF=1": "OK",
    "AT+CMGL=\"ALL\"": '+CMGL: 1,"REC READ","+1234567890","","24/01/15,10:30:00+00"\r\nHello from test\r\nOK',
    "AT+CMGS=": "> ",
    "AT+CUSD=1": "OK",
    "AT+QNWLOCK=\"common/lte\",0": "OK",
    "AT+QNWPREFCFG=\"mode_pref\"": "+QNWPREFCFG: \"mode_pref\",NR5G:LTE\r\nOK",
}

def handle_client(conn, addr):
    """Handle a client connection"""
    print(f"[MODEM] Client connected from {addr}")
    buffer = b""
    
    try:
        while True:
            data = conn.recv(1024)
            if not data:
                break
            
            buffer += data
            
            # Process complete commands (ending with \r or \n)
            while b'\r' in buffer or b'\n' in buffer:
                if b'\r' in buffer:
                    idx = buffer.index(b'\r')
                    cmd = buffer[:idx].decode('utf-8', errors='ignore').strip()
                    buffer = buffer[idx+1:]
                else:
                    idx = buffer.index(b'\n')
                    cmd = buffer[:idx].decode('utf-8', errors='ignore').strip()
                    buffer = buffer[idx+1:]
                
                if not cmd:
                    continue
                
                print(f"[MODEM] Received: {cmd}")
                
                # Check for Ctrl+Z (SMS end)
                if '\x1a' in cmd:
                    response = "+CMGS: 1\r\nOK"
                    conn.send(response.encode() + b'\r\n')
                    print(f"[MODEM] Sent: {response}")
                    continue
                
                # Find matching response
                response = None
                for pattern, resp in AT_RESPONSES.items():
                    if cmd.startswith(pattern) or cmd == pattern:
                        response = resp
                        break
                
                if response is None:
                    # Default response for unknown commands
                    response = "ERROR"
                
                conn.send(response.encode() + b'\r\n')
                print(f"[MODEM] Sent: {response}")
                
    except Exception as e:
        print(f"[MODEM] Client error: {e}")
    finally:
        conn.close()
        print(f"[MODEM] Client disconnected")

def start_server(port):
    """Start mock modem server on given port"""
    server = socket.socket(socket.AF_INET, socket.SOCK_STREAM)
    server.setsockopt(socket.SOL_SOCKET, socket.SO_REUSEADDR, 1)
    server.bind(('0.0.0.0', port))
    server.listen(5)
    
    print(f"[MODEM] Server listening on port {port}")
    
    while True:
        try:
            conn, addr = server.accept()
            thread = threading.Thread(target=handle_client, args=(conn, addr))
            thread.daemon = True
            thread.start()
        except Exception as e:
            print(f"[MODEM] Server error: {e}")
            break

if __name__ == "__main__":
    print("[MODEM] Starting mock Quectel modem server...")
    
    # Start servers for both ports
    t1 = threading.Thread(target=start_server, args=(12345,))
    t2 = threading.Thread(target=start_server, args=(12346,))
    t1.daemon = True
    t2.daemon = True
    t1.start()
    t2.start()
    
    print("[MODEM] Servers running on ports 12345 and 12346")
    
    # Keep main thread alive
    try:
        while True:
            time.sleep(1)
    except KeyboardInterrupt:
        print("\n[MODEM] Shutting down...")
        sys.exit(0)
