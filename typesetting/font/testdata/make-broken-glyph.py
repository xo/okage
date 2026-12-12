# Writes Roboto-BrokenGlyph.ttf, a subset of Roboto-Regular.ttf with the
# glyphs .notdef, A and B, whose glyph .notdef has only its header of 10
# bytes, as in the subset of bug1175962.pdf of pdf.js (D111). Run it in this
# folder with fontTools:
#
#   python3 make-broken-glyph.py Roboto-Regular.ttf Roboto-BrokenGlyph.ttf
import io, struct, sys
from fontTools.ttLib import TTFont
from fontTools import subset

src, dst = sys.argv[1], sys.argv[2]
f = TTFont(src, recalcTimestamp=False)
opts = subset.Options()
opts.notdef_outline = True
opts.layout_features = []
opts.hinting = False
s = subset.Subsetter(opts)
s.populate(text="AB")
s.subset(f)
buf = io.BytesIO()
f.save(buf, reorderTables=True)
data = bytearray(buf.getvalue())

n = struct.unpack(">H", data[4:6])[0]
tabs = {}
for i in range(n):
    tag, cs, off, ln = struct.unpack(">4sIII", data[12 + 16 * i : 28 + 16 * i])
    tabs[tag.decode()] = (i, off, ln)
_, goff, gln = tabs["glyf"]
_, loff, lln = tabs["loca"]
hoff = tabs["head"][1]
loclong = struct.unpack(">h", data[hoff + 50 : hoff + 52])[0] == 1
if loclong:
    loca = list(struct.unpack(">%dI" % (lln // 4), data[loff : loff + lln]))
else:
    loca = [2 * x for x in struct.unpack(">%dH" % (lln // 2), data[loff : loff + lln])]
glyf = data[goff : goff + gln]
glyphs = [bytes(glyf[loca[i] : loca[i + 1]]) for i in range(len(loca) - 1)]
glyphs[0] = glyphs[0][:10] + b"\0\0"
newglyf = b""
newloca = [0]
for g in glyphs:
    newglyf += g
    newloca.append(len(newglyf))
if loclong:
    newlocab = struct.pack(">%dI" % len(newloca), *newloca)
else:
    newlocab = struct.pack(">%dH" % len(newloca), *[x // 2 for x in newloca])
assert len(newlocab) == lln

body = {t: bytes(data[o : o + l]) for t, (i, o, l) in tabs.items()}
body["glyf"] = newglyf
body["loca"] = newlocab
body["head"] = body["head"][:8] + b"\0\0\0\0" + body["head"][12:]


def checksum(b):
    b = b + b"\0" * (-len(b) % 4)
    return sum(struct.unpack(">%dI" % (len(b) // 4), b)) & 0xFFFFFFFF


order = sorted(tabs.items(), key=lambda kv: kv[1][1])
out = bytearray(data[: 12 + 16 * n])
recs = {}
for t, _ in order:
    b = body[t]
    recs[t] = (len(out), len(b))
    out += b + b"\0" * (-len(b) % 4)
for t, (i, _, _) in tabs.items():
    o, l = recs[t]
    struct.pack_into(">4sIII", out, 12 + 16 * i, t.encode(), checksum(body[t]), o, l)
struct.pack_into(">I", out, recs["head"][0] + 8, (0xB1B0AFBA - checksum(bytes(out))) & 0xFFFFFFFF)
with open(dst, "wb") as fh:
    fh.write(out)
