from http.server import BaseHTTPRequestHandler, HTTPServer

class Handler(BaseHTTPRequestHandler):
    def do_POST(self):
        length = int(self.headers.get("Content-Length", 0))
        body = self.rfile.read(length)

        print("Received webhook:")
        print(body.decode())

        self.send_response(200)
        self.end_headers()
        self.wfile.write(b"ok")

server = HTTPServer(("localhost", 9000), Handler)

print("Listening on http://localhost:9000")
server.serve_forever()