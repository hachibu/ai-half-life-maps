"""Seasonal sign artwork, curb detail and rain splashes on the busy streets."""
from PIL import Image, ImageDraw,ImageFont
import numpy as np
from math import pi,cos,sin
from materials import label,img,mix,mesh,ease
def rolling(im):
    w,h=im.size;x,y=mesh(w,h);r=np.random.default_rng(6386)
    road=np.asarray(im).astype(float)
    # Only send a ripple through a puddle, never on painted stripes or a dry patch.
    reflected=(road[:,:,2]-road[:,:,0]>22)&(road[:,:,2]>81)
    field=np.zeros((8,h,w))
    for px,py in r.integers([11,22],[w-11,h-22],(330,2)):
        if not reflected[py,px]:continue
        if abs(py-h/2)<9:continue
        phase=r.integers(0,8)
        box=np.s_[py-10:py+11,px-10:px+11]
        rr=np.hypot(x[box]-px,y[box]-py)
        size=r.uniform(1.1,1.75)
        for k in range(6):
            rad=1+k*size
            s=50*(1-k*.15)
            ripple=s*np.exp(-((rr-rad)*1.2)**2)-.53*s*np.exp(-((rr-rad+1.35)*1.1)**2)
            field[(phase+k)%8][box]+=ripple
    return {f'+{i}JC_STREET':img(road+(shift*reflected)[...,None]) for i,shift in enumerate(field)}

def drains(im):
    w,h=im.size;d=ImageDraw.Draw(im)
    for a,b in [(65,4),(327,229)]:
        d.rounded_rectangle((a,b,a+43,b+22),3,(31,36,42),(93,99,96),2)
        for i in range(5,42,5):
            d.line((a+i,b+2,a+i,b+20),(69,74,78),2)
            d.line((a+i+1,b+3,a+i+1,b+19),(116,122,122))
        d.line((a+2,b+11,a+41,b+11),(92,106,111),2)
        for u in [a+2,a+40]:
            for v in [b+2,b+19]:d.point((u,v),(165,164,139))
    return im

def mural(welcome):
    w,h=256,128
    x,y=mesh(w,h)
    c1,c2=(25,32,72),(231,96,88)
    im=img(mix(c1,c2,y/118))
    d=ImageDraw.Draw(im)
    ivory=(255,241,202);sun=(255,184,61);navy=(14,31,47);mint=(78,209,163)
    if welcome:
        d.ellipse((174,38,239,103),sun)
        for i in range(12):
            d.line((165,66+4*i,244,66+4*i),(201,99,104))
        for i,c in enumerate([(65,84,101),(43,103,98),(21,63,72)]):
            d.polygon([(0,128)]+[(k,83+13*i+int(14*sin(.032*k+1.9*i)+5*sin(.09*k+2*i))) for k in range(0,260,2)]+[(256,128)],c)
        for i,u in enumerate([9,24,40,217,236,248]):
            h=32+int(15*sin(i*3.4))
            for v in [120,110,100]:
                d.polygon([(u-12,v),(u,v-h),(u+12,v)],navy)
        label(d,96,26,'WELCOME TO',19,ivory)
        label(d,99,59,'JUSTINCON',32,navy);label(d,96,56,'JUSTINCON',32,sun)
        label(d,125,105,'NEIMAN ROAD',17,ivory)
    else:
        for i in range(22):
            u=i*13
            d.line((u,2,u-14,31),mint,2)
        for u in range(0,260,10):
            d.rectangle((u,117-abs(23*sin(u*.14)),u+4,118),navy)
        d.ellipse((82,17,174,109),sun,navy,5)
        d.arc((75,9,181,115),180,355,navy,8)
        for k in (85,171):
            d.rounded_rectangle((k-10,51,k+10,79),6,navy,ivory,3)
        for k in (98,132):d.rounded_rectangle((k,48,k+26,65),5,navy)
        d.line((100,50,156,50),navy,5)
        d.arc((108,52,149,89),25,155,navy,5)
        label(d,42,62,'SUMMER',16,ivory);label(d,215,62,'STORM',16,ivory)
        for i in (29,207):
            d.polygon([(i+11,75),(i+3,90),(i+12,90),(i+5,104),(i+23,86),(i+16,86),(i+23,75)],sun)
    d.rectangle((0,0,255,127),outline=navy,width=6)
    d.rectangle((6,6,249,121),outline=ivory,width=2)
    return im.resize((128,64),Image.Resampling.LANCZOS)
def art():
    first=mural(True)
    im=Image.new('RGB',(64,32),(80,53,36));d=ImageDraw.Draw(im)
    d.rectangle((1,1,62,30),outline=(160,110,70))
    im.paste(first.crop((74,19,121,57)).resize((56,24),Image.Resampling.LANCZOS),(4,4))
    return {'TUNMURAL2':first,'TUNMURAL5':mural(False),'PICTURE':im}
