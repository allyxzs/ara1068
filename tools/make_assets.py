#!/usr/bin/env python3
"""Generate print.png and demo.gif (PIL only, offline, deterministic)."""
import os
from PIL import Image, ImageDraw, ImageFont
ROOT = os.path.join(os.path.dirname(os.path.abspath(__file__)), "..")
ACCENT = "#ff9f43"; ACCENT2 = "#ff7b2e"
def font(size, bold=False):
    for p in ["/usr/share/fonts/truetype/dejavu/DejaVuSans-Bold.ttf" if bold else "/usr/share/fonts/truetype/dejavu/DejaVuSans.ttf"]:
        if os.path.exists(p): return ImageFont.truetype(p, size)
    return ImageFont.load_default()
def hx(c): return tuple(int(c[i:i+2],16) for i in (1,3,5))
ROWS = [
    ("Line 5 · Airport", [9.5,9.0,8.5,9.0], 9.03, "CRITICAL", (239,68,68)),
    ("Line 1 · Central", [8.5,6.0,5.5,7.0], 6.78, "HIGH", (255,159,67)),
    ("Line 2 · North", [4.0,8.8,6.5,5.0], 6.22, "HIGH", (255,159,67)),
    ("Line 3 · Harbor", [6.0,5.0,9.2,4.0], 6.20, "HIGH", (255,159,67)),
    ("Line 6 · Riverside", [5.5,4.5,4.0,6.0], 4.90, "MODERATE", (250,204,21)),
    ("Line 4 · University", [3.0,2.5,2.0,3.5], 2.68, "LOW", (34,197,94)),
]
def dot_color(v):
    return (239,68,68) if v>=7.5 else (255,159,67) if v>=5.5 else (250,204,21) if v>=3 else (34,197,94)
def frame(t=0.0):
    W,H=1200,750
    img=Image.new("RGB",(W,H),(18,11,5)); d=ImageDraw.Draw(img,"RGBA")
    for y in range(H):
        d.line([(0,y),(W,y)],fill=(int(18+12*y/H),int(11+7*y/H),int(5+3*y/H)))
    d.ellipse([-180,-220,420,320],fill=hx(ACCENT)+(55,))
    d.ellipse([820,420,1360,900],fill=hx(ACCENT2)+(45,))
    d.rounded_rectangle([48,36,620,92],28,fill=(255,255,255,18),outline=hx(ACCENT)+(120,))
    d.text((72,50),"ARA 1068 · Public Transport Guardian",font=font(25,True),fill=(255,243,230))
    for i,lab in enumerate(["EN","PT","ES"]):
        x=930+i*72
        d.rounded_rectangle([x,36,x+60,92],28,fill=hx(ACCENT) if i==0 else (255,255,255,20))
        d.text((x+16,52),lab,font=font(20,True),fill=(42,21,2) if i==0 else (255,228,199))
    d.text((52,118),"Risk matrix by line",font=font(32,True),fill=(255,243,230))
    # hero: matrix card
    d.rounded_rectangle([48,172,800,700],32,fill=(255,255,255,16),outline=hx(ACCENT)+(110,),width=2)
    heads=["CROWD","MAINT.","SAFETY","PUNCT.","OVERALL"]
    xs=[330,430,530,630,712]
    for x,h in zip(xs,heads):
        d.text((x,192),h,font=font(16,True),fill=hx(ACCENT))
    sel=int(t*len(ROWS))%len(ROWS)
    for i,(name,vals,risk,lvl,col) in enumerate(ROWS):
        y=228+i*76
        if i==sel:
            d.rounded_rectangle([68,y-8,780,y+58],18,fill=hx(ACCENT)+(38,),outline=hx(ACCENT),width=3)
        d.text((84,y+6),name,font=font(21,True),fill=(255,255,255))
        for x,v in zip(xs[:4],vals):
            c=dot_color(v)
            d.ellipse([x,y+6,x+20,y+26],fill=c)
            d.text((x+26,y+4),f"{v:.1f}",font=font(20,True),fill=(255,243,230))
        d.text((xs[4],y-2),f"{risk:.2f}",font=font(24,True),fill=col)
        d.text((xs[4],y+28),lvl,font=font(14,True),fill=col)
    # side: action plan of selected
    name,vals,risk,lvl,col=ROWS[sel]
    d.rounded_rectangle([824,172,1152,470],32,fill=(255,255,255,16),outline=hx(ACCENT)+(110,),width=2)
    d.text((850,196),"ACTION PLAN",font=font(18,True),fill=hx(ACCENT))
    d.text((850,228),f"{risk:.2f}",font=font(58,True),fill=hx(ACCENT))
    d.text((850,300),name,font=font(21,True),fill=(255,255,255))
    d.text((850,334),lvl,font=font(19,True),fill=col)
    for j in range(3):
        yy=378+j*30
        d.ellipse([850,yy+4,864,yy+18],fill=hx(ACCENT))
        d.rounded_rectangle([876,yy+4,876+180-j*28,yy+16],6,fill=(255,255,255,90))
    cards=[("MEAN RISK","5.97"),("HIGH / CRITICAL","4 / 6")]
    for i,(lab,val) in enumerate(cards):
        y=494+i*106
        d.rounded_rectangle([824,y,1152,y+92],28,fill=(255,255,255,18),outline=(255,255,255,45))
        d.text((850,y+14),lab,font=font(17,True),fill=hx(ACCENT))
        d.text((850,y+40),val,font=font(34,True),fill=(255,255,255))
    return img
def main():
    os.makedirs(os.path.join(ROOT,"assets"),exist_ok=True)
    frame(0.0).save(os.path.join(ROOT,"assets","print.png"))
    frames=[frame(i/12) for i in range(12)]
    frames[0].save(os.path.join(ROOT,"assets","demo.gif"),save_all=True,append_images=frames[1:],duration=160,loop=0)
    print("assets ok")
if __name__=="__main__": main()
