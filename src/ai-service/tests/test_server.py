import http.client
import json
import logging
import struct
import threading
import unittest
import zlib

from palette_service.server import MAX_BYTES, make_server
from tests.helpers import contract_problems, photo


def huge_png():
    data = bytearray(photo(fmt="PNG"))
    data[16:24] = struct.pack(">II", 7000, 7000)
    data[29:33] = struct.pack(">I", zlib.crc32(bytes(data[12:29])))
    return bytes(data)


class ServerTest(unittest.TestCase):
    @classmethod
    def setUpClass(cls):
        cls.server = make_server(port=0)
        cls.port = cls.server.server_address[1]
        cls.thread = threading.Thread(target=cls.server.serve_forever, daemon=True)
        cls.thread.start()

    @classmethod
    def tearDownClass(cls):
        cls.server.shutdown()
        cls.server.server_close()

    def request(self, method, path, body=None, headers=None):
        conn = http.client.HTTPConnection("127.0.0.1", self.port, timeout=5)
        try:
            conn.request(method, path, body=body, headers=headers or {})
            resp = conn.getresponse()
            return resp.status, resp.getheader("Content-Type"), json.loads(resp.read())
        finally:
            conn.close()

    def post(self, data, content_type="image/jpeg", path="/v1/palette-estimates"):
        return self.request("POST", path, data, {"Content-Type": content_type})

    def test_jpeg_and_png_follow_contract(self):
        for data, ctype in ((photo(), "image/jpeg"), (photo(fmt="PNG"), "image/png")):
            with self.subTest(ctype=ctype):
                status, got_type, body = self.post(data, ctype)
                self.assertEqual(status, 200)
                self.assertEqual(got_type, "application/json")
                self.assertEqual(contract_problems(body), [])
                self.assertTrue(body["quality"]["usable"])

    def test_poor_photo_is_unusable_not_an_error(self):
        status, _, body = self.post(photo(size=(100, 100), color=(5, 5, 5)))
        self.assertEqual(status, 200)
        self.assertEqual(contract_problems(body), [])
        self.assertFalse(body["quality"]["usable"])
        self.assertEqual(body["quality"]["flags"], ["low_resolution", "too_dark"])

    def test_rejects_bad_requests(self):
        jpeg = photo()
        cases = [
            ("wrong content type", jpeg, "image/gif", 415),
            ("png declared as jpeg", photo(fmt="PNG"), "image/jpeg", 400),
            ("not an image", b"hello, not an image", "image/jpeg", 400),
            ("truncated jpeg", jpeg[: len(jpeg) // 2], "image/jpeg", 400),
            ("huge dimensions", huge_png(), "image/png", 400),
            ("empty", b"", "image/jpeg", 400),
        ]
        for name, data, ctype, want in cases:
            with self.subTest(name):
                status, _, body = self.post(data, ctype)
                self.assertEqual(status, want)
                self.assertIn("error", body)

    def test_rejects_oversized_body_without_reading_it(self):
        conn = http.client.HTTPConnection("127.0.0.1", self.port, timeout=5)
        try:
            conn.putrequest("POST", "/v1/palette-estimates")
            conn.putheader("Content-Type", "image/jpeg")
            conn.putheader("Content-Length", str(MAX_BYTES + 1))
            conn.endheaders()
            resp = conn.getresponse()
            self.assertEqual(resp.status, 413)
        finally:
            conn.close()

    def test_unknown_paths(self):
        self.assertEqual(self.post(photo(), path="/other")[0], 404)
        self.assertEqual(self.request("GET", "/v1/palette-estimates")[0], 404)
        self.assertEqual(self.request("GET", "/health")[2], {"status": "ok"})

    def test_logs_hold_no_request_content(self):
        with self.assertLogs("palette_service", level="INFO") as logs:
            self.request("POST", "/v1/palette-estimates?guest=anna@example.com", photo(), {"Content-Type": "image/jpeg", "X-Guest-ID": "a" * 32})
        text = "\n".join(logs.output)
        self.assertIn("POST /v1/palette-estimates 200", text)
        for secret in ("anna@example.com", "a" * 32, "127.0.0.1"):
            self.assertNotIn(secret, text)


if __name__ == "__main__":
    unittest.main()
