import io
import re

from PIL import Image

FLAGS = {"too_dark", "too_bright", "blurry", "low_resolution", "no_face", "multiple_faces", "face_too_small", "color_cast"}
SEASONS = {"spring", "summer", "autumn", "winter"}
HEX = re.compile(r"^#[0-9a-f]{6}$")


def encode(image, fmt):
    buf = io.BytesIO()
    image.save(buf, fmt)
    return buf.getvalue()


def photo(size=(400, 300), color=(128, 110, 100), fmt="JPEG", mode="RGB"):
    return encode(Image.new(mode, size, color), fmt)


def contract_problems(body):
    problems = []
    if set(body) != {"modelVersion", "quality", "suggestedColors", "season", "uncertainty"}:
        problems.append("fields")
        return problems
    q = body["quality"]
    if set(q) != {"usable", "flags"} or not isinstance(q["usable"], bool):
        problems.append("quality")
        return problems
    if not isinstance(body["modelVersion"], str) or not 1 <= len(body["modelVersion"]) <= 64:
        problems.append("modelVersion")
    if not 0 <= body["uncertainty"] <= 1:
        problems.append("uncertainty")
    if len(q["flags"]) != len(set(q["flags"])) or not set(q["flags"]) <= FLAGS:
        problems.append("flags")
    colors = body["suggestedColors"]
    if len(colors) > 12 or len(colors) != len(set(colors)) or not all(HEX.match(c) for c in colors):
        problems.append("suggestedColors")
    if body["season"] is not None and body["season"] not in SEASONS:
        problems.append("season")
    if not q["usable"] and (colors or body["season"] is not None or not q["flags"]):
        problems.append("unusable")
    return problems
