import unittest
from unittest.mock import patch

import verify


class VerificationTests(unittest.TestCase):
    def test_strict_percentile_and_error_limits(self):
        good = (.025, True)
        self.assertTrue(verify.stats([good] * 95 + [(1, True)] * 5)["passed"])
        self.assertFalse(verify.stats([good] * 94 + [(1, True)] * 6)["passed"])
        self.assertFalse(verify.stats([good] * 99 + [(.01, False)])["passed"])
        self.assertTrue(verify.stats([good] * 199 + [(.01, False)])["passed"])
        self.assertEqual(verify.measure(lambda: False)["failed"], 200)

    @patch("verify.report")
    def test_scaling_stops_on_first_error(self, _report):
        with self.assertRaisesRegex(ValueError, "scaling stopped"):
            verify.scale(lambda: False, 5)

    @patch("verify.http.client.HTTPConnection")
    def test_rejects_mixed_release_or_html_disguised_as_javascript(self, client):
        origin = verify.urlsplit("http://127.0.0.1:8080")
        res = client.return_value.getresponse.return_value
        res.status = 200
        res.getheader.side_effect = {"X-Release": "v1"}.get
        with self.assertRaisesRegex(ValueError, "unexpected release"):
            verify.get(origin, "/", "v2", {"text/html"})
        res.headers.get_content_type.return_value = "text/html"
        with self.assertRaisesRegex(ValueError, "content type"):
            verify.get(origin, "/assets/app.js", "v1", {"text/javascript"})

    @patch("verify.get")
    def test_rejects_incomplete_build(self, get):
        get.side_effect = [
            (b'{"status":"ok","service":"cloudfolio"}', "a"),
            (b'<title>CloudFolio</title><script src="/assets/app.js"></script>', "a"),
        ]
        with self.assertRaisesRegex(ValueError, "missing JS or CSS"):
            verify.check_release(None, "v1")
