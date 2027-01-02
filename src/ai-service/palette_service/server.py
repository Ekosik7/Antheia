import argparse
import io
import json
import logging
import warnings
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer
from urllib.parse import urlsplit

from PIL import Image, UnidentifiedImageError

from .quality import estimate

PATH = "/v1/palette-estimates"
MAX_BYTES = 3 << 20
MAX_SIDE = 6000
FORMATS = {"image/jpeg": "JPEG", "image/png": "PNG"}

log = logging.getLogger("palette_service")


class BadImage(Exception):
    pass


def decode(data: bytes, content_type: str) -> Image.Image:
    with warnings.catch_warnings():
        warnings.simplefilter("error", Image.DecompressionBombWarning)
        try:
            image = Image.open(io.BytesIO(data))
            if image.format != FORMATS[content_type]:
                raise BadImage("content does not match Content-Type")
            if max(image.size) > MAX_SIDE:
                raise BadImage("image is larger than 6000 pixels")
            image.load()
        except BadImage:
            raise
        except (UnidentifiedImageError, OSError, SyntaxError, ValueError,
                Image.DecompressionBombError, Image.DecompressionBombWarning):
            raise BadImage("image cannot be decoded")
    return image


class Handler(BaseHTTPRequestHandler):
    server_version = "palette-service"
    sys_version = ""

    def route(self):
        return urlsplit(self.path).path

    def do_POST(self):
        if self.route() != PATH:
            return self.reply(404, {"error": "not found"})
        content_type = self.headers.get("Content-Type", "").split(";")[0].strip().lower()
        if content_type not in FORMATS:
            return self.reply(415, {"error": "Content-Type must be image/jpeg or image/png"})
        try:
            length = int(self.headers.get("Content-Length", ""))
        except ValueError:
            return self.reply(411, {"error": "Content-Length is required"})
        if length <= 0:
            return self.reply(400, {"error": "empty body"})
        if length > MAX_BYTES:
            return self.reply(413, {"error": "image is larger than 3 MB"})

        data = self.rfile.read(length)
        try:
            image = decode(data, content_type)
        except BadImage as err:
            return self.reply(400, {"error": str(err)})
        finally:
            del data
        try:
            result = estimate(image)
        finally:
            image.close()
        self.reply(200, result)

    def do_GET(self):
        if self.route() == "/health":
            return self.reply(200, {"status": "ok"})
        self.reply(404, {"error": "not found"})

    def reply(self, status, body):
        raw = json.dumps(body).encode()
        self.send_response(status)
        self.send_header("Content-Type", "application/json")
        self.send_header("Content-Length", str(len(raw)))
        if status != 200:
            self.send_header("Connection", "close")
            self.close_connection = True
        self.end_headers()
        self.wfile.write(raw)

    def log_request(self, code="-", size="-"):
        log.info("%s %s %s", self.command, self.route(), code)

    def log_message(self, format, *args):
        pass


def make_server(host="127.0.0.1", port=8090):
    return ThreadingHTTPServer((host, port), Handler)


def main():
    parser = argparse.ArgumentParser(description="ANTHEIA palette estimate service")
    parser.add_argument("--host", default="127.0.0.1")
    parser.add_argument("--port", type=int, default=8090)
    args = parser.parse_args()
    logging.basicConfig(level=logging.INFO, format="%(asctime)s %(message)s")
    server = make_server(args.host, args.port)
    log.info("palette service listening on %s:%d", args.host, args.port)
    try:
        server.serve_forever()
    except KeyboardInterrupt:
        pass
    finally:
        server.server_close()


if __name__ == "__main__":
    main()
