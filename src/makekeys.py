"""Generate the offline keyboard data and 36px character masks."""
import pathlib, subprocess, collections, zlib, struct, re
from PIL import ImageFont
chars = []
for row in range(0xb0,0xf8):
    for col in range(0xa1,0xff):
        c = bytes([row,col]).decode('gb2312','ignore')
        if c: chars.append(c)
s = subprocess.check_output([__import__('sys').argv[1]], input=('\n'.join(chars)+'\n').encode()).decode()
d = collections.defaultdict(list)
for line in s.splitlines():
    char, key = line.split(' ',1)
    if re.fullmatch('[a-z]+',key): d[key].append(char)
for py,word in [('zhong','中重钟终众'),('chong','虫宠冲重'),('le','乐了'),('yue','月越约岳乐'),('chang','长常场唱'),('xing','星行形醒兴'),('mao','猫毛帽茂'),('gou','狗够沟购'),('ying','影鹰樱应英'),('hai','海还孩'),('de','的得地'),('zhao','照找朝'),('tu','图兔土'),('xiao','小笑晓肖'),('wan','晚万完玩'),('ye','夜叶也野'),('bai','白百摆'),('hei','黑'),('hua','花画话华'),('feng','风枫峰封'),('wu','雾五午舞无屋'),('shu','书树数舒叔'),('yun','云运韵'),('lv','绿旅律吕'),('nv','女'),('tian','天田甜填'),('yu','雨鱼玉遇与宇羽语'),('shui','水睡谁'),('shuo','说硕'),('hui','会灰回绘辉'),('tou','头偷透投'),('kong','空孔控'),('shan','山闪善衫'),('lin','林临琳霖'),('ri','日'),('luo','落罗洛萝'),('qi','七起气期奇汽骑'),('tuo','托脱拖'),('zhi','只纸知之指至'),('bi','壁笔碧比毕'),('zhang','张章长'),('kan','看砍刊')]:
    d[py]=list(dict.fromkeys(word+''.join(d[py])))
pathlib.Path('pinyin.txt').write_text(''.join(k+' '+''.join(d[k])+'\n' for k in sorted(d)))
font=ImageFont.truetype('/System/Library/Fonts/Hiragino Sans GB.ttc',36,index=2)
data=bytearray()
for c in chars:
    g,offset=font.getmask2(c,mode='L',anchor='lm')
    data.extend(struct.pack('<IBBBBbb',ord(c),36,36,*g.size,*offset))
    data.extend(bytes(g))
pathlib.Path('han.dat').write_bytes(zlib.compress(data,7))
print(len(chars),len(d),len(data))
