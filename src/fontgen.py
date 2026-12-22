"""Typeset the finite UI character set for offline use. No device font dependency."""
from PIL import ImageFont
from pathlib import Path
import struct, re, zlib
strings = ''.join(t.read_text() for t in Path('.').glob('*.go'))
chars = sorted(set(re.findall(r'[\u3000-\u9fff\uff00-\uffef·—]', strings)) | set('1234567890 /·.-ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz_…+?!,;:()[]#&@%~，。！？（）、：；《》“”‘’'))
data=bytearray()
for size in [27,32,36,42,50,60]:
    serif=size in (27,60)
    font=ImageFont.truetype('/System/Library/Fonts/Supplemental/Songti.ttc' if serif else '/System/Library/Fonts/Hiragino Sans GB.ttc',size,index=(0 if size==60 else 6) if serif else (0 if size==32 else 2))
    for char in chars:
        if size==60 and char not in '壁纸管理':continue
        glyph,offset=font.getmask2(char,mode='L',anchor='lm')
        width,height=glyph.size
        data.extend(struct.pack('<IBBBBbb',ord(char),size,round(font.getlength(char)),width,height,*offset))
        data.extend(bytes(glyph))
Path('labels.dat').write_bytes(zlib.compress(data,9))
