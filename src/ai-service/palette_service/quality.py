from dataclasses import dataclass, field

from PIL import Image, ImageStat

MODEL_VERSION = "baseline-0"
MIN_SIDE = 256
DARK_LUMA = 50.0
BRIGHT_LUMA = 205.0
ANALYSIS_SIDE = 512


@dataclass
class Quality:
    usable: bool
    flags: list = field(default_factory=list)


def check_quality(image: Image.Image) -> Quality:
    flags = []
    if min(image.size) < MIN_SIDE:
        flags.append("low_resolution")

    small = image.convert("RGB")
    small.thumbnail((ANALYSIS_SIDE, ANALYSIS_SIDE))
    luma = ImageStat.Stat(small.convert("L")).mean[0]
    if luma < DARK_LUMA:
        flags.append("too_dark")
    elif luma > BRIGHT_LUMA:
        flags.append("too_bright")

    return Quality(usable=not flags, flags=flags)


def estimate(image: Image.Image) -> dict:
    quality = check_quality(image)
    return {
        "modelVersion": MODEL_VERSION,
        "quality": {"usable": quality.usable, "flags": quality.flags},
        "suggestedColors": [],
        "season": None,
        "uncertainty": 1.0,
    }
