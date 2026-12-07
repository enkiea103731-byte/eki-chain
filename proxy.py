import http.server, urllib.request, os, subprocess, time
PORT = int(os.environ.get("PORT", "10000"))
subprocess.Popen(["geth","--datadir","/data","--networkid","70101","--http","--http.addr","127.0.0.1","--http.port","8545","--http.api","eth,net,web3","--http.corsdomain","*","--http.vhosts","*","--syncmode","full","--gcmode","archive","--port","30303","--authrpc.port","8551","--nodiscover","--maxpeers","0"])
time.sleep(2)
class H(http.server.BaseHTTPRequestHandler):
    def do_POST(self):
        length = int(self.headers.get('Content-Length', 0))
        body = self.rfile.read(length)
        req = urllib.request.Request("http://127.0.0.1:8545/", data=body, headers={"Content-Type": "application/json"})
        try:
            with urllib.request.urlopen(req) as r:
                data = r.read()
                self.send_response(200)
                self.send_header("Content-Type", "application/json")
                self.send_header("Access-Control-Allow-Origin", "*")
                self.end_headers()
                self.wfile.write(data)
        except Exception as e:
            self.send_response(500); self.end_headers(); self.wfile.write(str(e).encode())
    def do_GET(self):
        self.send_response(200); self.end_headers(); self.wfile.write(b'{"status":"EKI LIVE"}')
    def do_OPTIONS(self):
        self.send_response(200); self.send_header("Access-Control-Allow-Origin", "*"); self.send_header("Access-Control-Allow-Headers", "*"); self.end_headers()
    def log_message(self, *a): pass
http.server.HTTPServer(("0.0.0.0", PORT), H).serve_forever()
