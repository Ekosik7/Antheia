import random
import re
import unittest
from pathlib import Path

from PIL import Image, ImageStat

from palette_service import quality

RECORD = (Path(__file__).resolve().parent.parent / "MODEL.md").read_text(encoding="utf-8")


class ModelRecordTest(unittest.TestCase):
    def test_record_matches_code(self):
        self.assertIn(f"# Model record: {quality.MODEL_VERSION}", RECORD)
        self.assertIn(f'MODEL_VERSION = "{quality.MODEL_VERSION}"', RECORD)
        documented = dict(re.findall(r"`([A-Z_]+) = ([0-9.]+)`", RECORD))
        self.assertEqual(set(documented), {"MIN_SIDE", "DARK_LUMA", "BRIGHT_LUMA", "ANALYSIS_SIDE"})
        for name, value in documented.items():
            with self.subTest(name=name):
                self.assertEqual(float(value), float(getattr(quality, name)))

    def test_same_image_gives_same_result(self):
        rng = random.Random(7)
        image = Image.new("RGB", (640, 480))
        image.putdata([(rng.randrange(256), rng.randrange(256), rng.randrange(256)) for _ in range(640 * 480)])
        first = quality.estimate(image)
        for _ in range(3):
            self.assertEqual(quality.estimate(image.copy()), first)

    def test_reduced_copy_keeps_brightness(self):
        image = Image.linear_gradient("L").resize((2400, 1800)).convert("RGB")
        full = ImageStat.Stat(image.convert("L")).mean[0]
        small = image.copy()
        small.thumbnail((quality.ANALYSIS_SIDE, quality.ANALYSIS_SIDE))
        reduced = ImageStat.Stat(small.convert("L")).mean[0]
        self.assertLess(abs(full - reduced), 1.0)

    def test_thresholds_are_exclusive(self):
        at_dark = Image.new("L", (400, 400), int(quality.DARK_LUMA))
        at_bright = Image.new("L", (400, 400), int(quality.BRIGHT_LUMA))
        just_small = Image.new("RGB", (quality.MIN_SIDE - 1, 400), (128, 128, 128))
        self.assertEqual(quality.check_quality(at_dark).flags, [])
        self.assertEqual(quality.check_quality(at_bright).flags, [])
        self.assertEqual(quality.check_quality(Image.new("RGB", (quality.MIN_SIDE, 400), (128, 128, 128))).flags, [])
        self.assertEqual(quality.check_quality(just_small).flags, ["low_resolution"])


if __name__ == "__main__":
    unittest.main()
