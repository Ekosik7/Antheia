import unittest

from PIL import Image

from palette_service.quality import MODEL_VERSION, check_quality, estimate
from tests.helpers import contract_problems


class QualityTest(unittest.TestCase):
    def test_normal_photo_is_usable(self):
        q = check_quality(Image.new("RGB", (400, 300), (128, 110, 100)))
        self.assertTrue(q.usable)
        self.assertEqual(q.flags, [])

    def test_flags(self):
        cases = {
            "low_resolution": Image.new("RGB", (200, 400), (128, 128, 128)),
            "too_dark": Image.new("RGB", (400, 400), (10, 10, 10)),
            "too_bright": Image.new("RGB", (400, 400), (250, 250, 250)),
        }
        for flag, image in cases.items():
            with self.subTest(flag=flag):
                q = check_quality(image)
                self.assertFalse(q.usable)
                self.assertEqual(q.flags, [flag])

    def test_several_flags_together(self):
        q = check_quality(Image.new("RGB", (100, 100), (5, 5, 5)))
        self.assertEqual(q.flags, ["low_resolution", "too_dark"])

    def test_other_image_modes(self):
        images = [
            Image.new("L", (400, 400), 128),
            Image.new("RGBA", (400, 400), (128, 128, 128, 255)),
            Image.new("P", (400, 400), 3),
            Image.new("I;16", (400, 400), 30000),
            Image.new("CMYK", (400, 400), (0, 0, 0, 100)),
        ]
        for image in images:
            with self.subTest(mode=image.mode):
                self.assertIsInstance(check_quality(image).usable, bool)

    def test_estimate_follows_contract_and_invents_nothing(self):
        for image in (Image.new("RGB", (400, 300), (128, 110, 100)), Image.new("RGB", (50, 50), (0, 0, 0))):
            body = estimate(image)
            self.assertEqual(contract_problems(body), [])
            self.assertEqual(body["modelVersion"], MODEL_VERSION)
            self.assertEqual(body["suggestedColors"], [])
            self.assertIsNone(body["season"])
            self.assertEqual(body["uncertainty"], 1.0)


if __name__ == "__main__":
    unittest.main()
