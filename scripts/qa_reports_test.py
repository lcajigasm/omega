import unittest

from benchmark_compare import compare, PAIRS
from benchmark_dirty import summarize


class Reports(unittest.TestCase):
    def setUp(self):
        row = dict(image_sha256="a"*64, workload_sha256="b"*64, binary_sha256="c"*64,
                   permissions="standard", version="1.0", platform="macOS 26 arm64",
                   before_bytes=100, rebuilt_bytes=120, seconds=3, questions=1,
                   errors=2, preserved=3, expected=4, managers=["brew"])
        self.pairs = {name: {"omega": row.copy(), peer: row.copy()} for name, peer in PAIRS.items()}

    def test_loss(self):
        self.pairs["agents"] = {"unsupported": "no build for architecture"}
        result = compare(self.pairs)
        self.assertEqual(result["cleanup"]["omega"]["net_bytes"], -20)
        self.assertEqual(result["cleanup"]["omega"]["errors"], 2)

    def test_mismatch(self):
        self.pairs["managers"]["topgrade"]["permissions"] = "root"
        with self.assertRaises(ValueError):
            compare(self.pairs)

    def test_quantiles(self):
        result = summarize([dict(scan=dict(ms=n, peak_bytes=21-n)) for n in range(1, 21)])
        self.assertEqual(result["scan"], dict(p50_ms=10, p95_ms=19, peak_bytes=20))


if __name__ == "__main__":
    unittest.main()
