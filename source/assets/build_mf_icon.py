from io import BytesIO
from pathlib import Path
import struct as s
import sys
from PIL import Image

target = Path(sys.argv[2]) if len(sys.argv) > 2 else Path(__file__).resolve().parents[1]
source = Path(sys.argv[1]) if len(sys.argv) > 1 else target / "assets" / "MF.png"
resource = target / "rsrc_windows_amd64.syso"
old = resource.read_bytes()
raw, reloc = s.unpack_from("<II", old, 40)
count = s.unpack_from("<H", old, 52)[0]
assert count == 8 and raw == 60 and old[20:25] == b".rsrc"
records = list(s.iter_unpack("<IIH", old[reloc:reloc + count * 10]))
directory = old[raw:raw + records[0][0]]
prefix = bytearray(directory)
table, ico_entries, images = [], [], []
image = Image.open(source).convert("RGBA")
box = image.getchannel("A").point(lambda x: 255 if x >= 40 else 0).getbbox()
assert box
image = image.crop(box)
for i, size in enumerate((16, 24, 32, 48, 64, 128, 256), 1):
    scaled = image.copy()
    scaled.thumbnail((round(size * .92), round(size * .92)), Image.Resampling.LANCZOS)
    square = Image.new("RGBA", (size, size))
    square.paste(scaled, ((size-scaled.width)//2, (size-scaled.height)//2))
    stream = BytesIO()
    square.save(stream, format="PNG", optimize=True)
    data = stream.getvalue()
    images.append(data)
    ico_entries.append((size % 256, size % 256, 0, 0, 1, 32, len(data)))
group = s.pack("<HHH", 0, 1, 7) + b"".join(s.pack("<BBBBHHIH", *row, i) for i, row in enumerate(ico_entries, 1))
assert len(group) == 104
for (entry, symbol, kind), payload in zip(records, [*images, group]):
    new_entry = len(prefix)
    needle = s.pack("<I", entry)
    slot = directory.find(needle)
    assert slot >= 0 and slot % 4 == 0
    assert directory.find(needle, slot+1) < 0
    s.pack_into("<I", prefix, slot, new_entry)
    prefix.extend(s.pack("<IIII", new_entry + 16, len(payload), 0, 0))
    prefix.extend(payload)
    prefix.extend(bytes(-len(prefix) % 8))
    table.append(s.pack("<IIH", new_entry, symbol, kind))
coff = bytearray(old[:raw])
s.pack_into("<I", coff, 8, raw + len(prefix) + count * 10)
s.pack_into("<I", coff, 36, len(prefix))
s.pack_into("<I", coff, 44, raw + len(prefix))
ico = bytearray(s.pack("<HHH", 0, 1, 7))
offset = 6 + 16 * 7
for row in ico_entries:
    ico.extend(s.pack("<BBBBHHII", *row, offset))
    offset += row[-1]
ico.extend(b"".join(images))
assert Image.open(BytesIO(ico)).size == (256, 256)
(target / "MF.ico").write_bytes(ico)
resource.write_bytes(coff + prefix + b"".join(table) + old[reloc + count * 10:])
(target / "assets" / "MF.png").write_bytes(source.read_bytes())
