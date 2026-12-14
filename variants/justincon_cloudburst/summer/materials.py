"""Weathered 8-bit GoldSrc materials for JustinCon Summer Storm. Inputs are generated map data."""
from pathlib import Path
from struct import pack,unpack_from
import numpy as np
from PIL import Image, ImageDraw, ImageFont
from math import sin,cos,pi
import re
R=np.random.default_rng(8675309)
def sat(x): return np.clip(x,0,1)
def ease(x):
    x=sat(x)
    return x*x*(3-2*x)
def mix(a,b,f):
    t=np.asarray(f)[...,None]
    return np.array(a)*(1-t)+np.array(b)*t
def img(a):return Image.fromarray(np.clip(a,0,255).astype('uint8'))
def mesh(w,h):
    y,x=np.mgrid[:h,:w]
    return x,y
def noise(x,y,n,m=None,w=None,h=None):
    # Bicubic-like interpolation of a periodic lattice, including at negative coordinates.
    m=m or n
    w=w or x.shape[1];h=h or x.shape[0]
    g=R.normal(size=(m,n))
    u=x*n/w;v=y*m/h
    i=np.floor(u).astype(int);j=np.floor(v).astype(int)
    s=ease(u-i); t=ease(v-j)
    return ((g[j%m,i%n]*(1-s)+g[j%m,(i+1)%n]*s)*(1-t)+(g[(j+1)%m,i%n]*(1-s)+g[(j+1)%m,(i+1)%n]*s)*t)
def fnoise(x,y,n,m=None,octaves=5):
    return sum(noise(x,y,n*2**i,(m or n)*2**i)*0.56**i for i in range(octaves))
def wet(a,x,y,strength=1.,pool=None):
    # Patches of standing water with cool reflected cloud bands, broken edges and tiny capillary rings.
    h,w=x.shape
    if pool is None:pool=fnoise(x,y,max(3,w//71),max(3,h//60))+.09*noise(x,y,w//4,h//4)
    p=ease((pool-.37)*3)
    ripple=fnoise(x,y,max(3,w//40),max(3,h//7),3)
    brightness=6*ripple+14*noise(x,y,3,3)
    b=mix(a,[98,126,145],.64)+brightness[...,None]
    b+=13*np.exp(-((pool-.7)*12)**2)[...,None]
    for i in range(round(w*h/920)):
        u,v=R.integers(9,w-9),R.integers(9,h-9)
        if p[v,u]<.2:continue
        sl=np.s_[v-8:v+9,u-8:u+9]
        r=np.hypot(x[sl]-u,y[sl]-v)
        rad=R.uniform(1.4,7)
        b[sl]+=((np.exp(-((r-rad)*1.65)**2)-.6*np.exp(-((r-rad+1)*1.6)**2))*R.uniform(14,42))[...,None]
    return mix(a,b,p*strength)
def leaves(im,count=22):
    d=ImageDraw.Draw(im);w,h=im.size
    for _ in range(count):
        x,y=R.integers(8,w-8),R.integers(8,h-8)
        c=[(104,110,52),(83,96,39),(146,125,61),(148,157,69),(92,120,46)][R.integers(5)]
        a=R.uniform(-pi,pi);l=R.uniform(1,4)
        at=lambda u,v:(round(x+u*cos(a)-v*sin(a)),round(y+u*sin(a)+v*cos(a)))
        d.polygon([at(-l,0),at(-1,l*.5),at(l,0),at(0,-l*.44)],c)
        d.line([at(-l-1,0),at(l*.4,0)],tuple(k*3//4 for k in c))
    return im
def lawn(hill=False):
    w=384 if not hill else 256;x,y=mesh(w,w)
    b=fnoise(x,y,4,4,6)
    flutter=noise(x,y,31,37)
    swath=.5+.5*np.tanh(np.sin(x*pi/48+y*pi/96+0.22*noise(x,y,4,4))*2.0)
    if hill:
        a=mix([40,72,48],[99,130,71],sat(.45+.23*b+.09*flutter))
        return img(a+R.normal(0,6,x.shape)[...,None])
    a=mix([32,65,32],[91,128,57],sat(.47+.18*b+.12*swath+.09*flutter))
    a+=R.normal(0,7,x.shape)[...,None]
    # Curved blades in small tufts, seeded from the same clump colour.
    result=img(a);d=ImageDraw.Draw(result)
    for _ in range(12000):
        u,v=R.integers(0,w,2)
        c=a[v,u]
        for i in range(int(R.integers(1,4))):
            k=R.uniform(.55,1.36);dx=int(R.integers(-2,3));dy=int(R.integers(1,5))
            tone=tuple(np.clip(c*k+[4,2,1],0,255).astype(int))
            d.line((u,v,u+dx,v-dy),tone)
    for _ in range(54):
        u,v=R.integers(0,w,2)
        d.point((u,v),(168,173,94));d.point((u+1,v),(205,189,110))
    return result
def foliage(hedge=False):
    w=128;x,y=mesh(w,w)
    f=fnoise(x,y,7,9,5)
    rgb=mix([12,41,26],[58,107,39] if hedge else [28,86,61],sat(.5+.25*f))
    result=img(rgb);d=ImageDraw.Draw(result)
    for _ in range(2200 if hedge else 520):
        u,v=R.integers(0,w,2); base=rgb[v,u];side=R.choice([-1,1])
        c=tuple((base*R.uniform(.75,1.25)+[13,21,6]).astype(int))
        for dx in (-w,0,w):
            a=u+dx
            if a < -9 or a>w+9:continue
            for dy in (-w,0,w):
                b=v+dy
                if b < -9 or b>w+9:continue
                if hedge:
                    d.polygon([(a,b),(a+2*side,b+2),(a+5*side,b+1),(a+2*side,b-1)],c)
                    d.line((a,b,a+3*side,b),tuple((base*.75).astype(int)))
                else:
                    for j in range(4):
                        d.line((a+j*side,b+j,a+(j*2-2)*side,b+j+4),c)
    return result
def asphalt(w,h):
    x,y=mesh(w,h)
    q=fnoise(x,y,6,4)
    grit=R.normal(0,10,x.shape)+3*noise(x,y,w//2,h//2)
    a=mix([30,36,43],[68,73,78],sat(.5+.14*q))+grit[...,None]
    # Darker longitudinal wear through the two traffic lanes.
    track=sum(np.exp(-((y-u)*.074)**2) for u in [36,91,165,220])
    a-=track[...,None]*8
    a+=((R.random(x.shape)<.025)*R.uniform(12,31,x.shape))[...,None]
    edge=ease(np.minimum(x,w-1-x)/40)*ease(np.minimum(y,h-1-y)/16)
    patches=fnoise(x,y,5,6)+.3*noise(x,y,4,12)+.25*track-.02
    return wet(a,x,y,.93,-.35+(patches+.35)*edge)
def stripe(a,mask,col,wear=.14):
    x,y=mesh(a.shape[1],a.shape[0])
    grunge=fnoise(x,y,20,16,4)+R.normal(size=x.shape)
    opacity=mask*sat(.9-wear*grunge-.6*(grunge>2.2))
    return mix(a,col,opacity)
def road():
    w,h=512,256;x,y=mesh(w,h)
    a=asphalt(w,h)
    for u in [0,255]:
        v=np.abs(y-u)
        a=mix(a,[112,119,120],(v<8)*.71)
        a[v==7]*=.5
        a[v==1]+=32
        a[(v<8)&(x%96==0)]*=.55
    border=stripe(a,(y>=13)&(y<17)|(y>=239)&(y<243),(193,197,185))
    mid=(np.abs(y-127.5)<6)&(np.abs(y-127.5)>2)
    main=stripe(border,mid,(225,168,53))
    # Small highway reflectors.
    for i in (64,320):
        main[126:130,i-2:i+2]=(229,192,88)
        main[129,i-2:i+2]=(117,89,48)
    # Painted stop bars and individually worn ladder stripes.
    cross=stripe(border[:,:160].copy(),(np.abs(x[:,:160]-80)<44)&(y[:,:160]%24<13)&(y[:,:160]>20)&(y[:,:160]<236),(207,214,202),.19)
    cross=stripe(cross,((x[:,:160]>143)&(x[:,:160]<151)&(y[:,:160]<113)&(y[:,:160]>21))|((x[:,:160]<17)&(x[:,:160]>9)&(y[:,:160]>143)&(y[:,:160]<235)),(198,203,196))
    xx,yy=mesh(256,256)
    # Unit-square corner, local (0,0) is the tip of the park.
    radius=np.hypot(xx,yy)
    turn=stripe(asphalt(256,256),np.abs(radius-240)<2,(189,195,190))
    turn=stripe(turn,(np.abs(radius-128)<6)&(np.abs(radius-128)>2),(224,167,53))
    turn[(xx>=248)|(yy>=248)]=[94,102,103]
    turn[(xx==249)|(yy==249)]=[41,47,51]
    # Junction in front of Old Ember. Continuous eastern shoulder and gaps for turns.
    junc=asphalt(256,256)
    junc=stripe(junc,(xx>235)&(xx<240),(191,201,190))
    junc=stripe(junc,((xx>122)&(xx<126)|(xx>130)&(xx<134))&(yy%52<26),(202,151,47))
    junc=stripe(junc,(xx<12)&(yy>16)&(yy<113),(207,208,192))
    return {'JC_STREET':leaves(img(main),24),'JC_BEND':leaves(img(turn),8),'JC_WALKX':leaves(img(cross),6),'JC_JCT':img(junc),'JC_DRIVE':leaves(img(asphalt(256,256)),15)}
def concrete(roof=False):
    x,y=mesh(256,256)
    seams=(x%64==0)|(y%64==0)
    bevel=(x%64==1)|(y%64==1)
    grunge=fnoise(x,y,8,6)+.5*noise(x,y,39)
    g=R.normal(0,6,x.shape)+grunge*6
    if roof:
        a=np.array([55,61,67])+g[...,None]
        seams=((x//64%2*48+y)%128==0)|(x%64==0)
        bevel=np.roll(seams,1,(0,1))
    else:
        g+=R.normal(0,4,(4,4))[y//64,x//64]
        a=np.array([133,133,128])+g[...,None]
    a[seams]*=.54;a[bevel]+=14
    a=wet(a,x,y,.73)
    return leaves(img(a),6 if roof else 21)
def court():
    # One UV field covers the four slabs. Inset panel has the same scale as its neighbours.
    w,h=512,256;x,y=mesh(w,h)
    a=mix([36,99,107],[49,128,142],sat(.4+.18*fnoise(x,y,6,4)))
    a[(x<35)|(x>477)]=[41,83,110]
    a[(x<8)|(x>=504)|(y<8)|(y>=248)]=[29,67,91]
    a+=R.normal(0,4.8,x.shape)[...,None]
    a[((x%32==0)|(y%32==0))]*=.87
    im=img(a);d=ImageDraw.Draw(im)
    coral=(232,91,63);cream=(221,224,200);navy=(24,55,76);gold=(246,181,73)
    d.rounded_rectangle((9,9,502,246),24,outline=cream,width=3)
    for k in (34,477,256):
        d.line((k,10,k,245),coral,4)
    for k in (163,349):d.line((k,11,k,244),navy,6)
    for u in [95,417]:
        for v in [64,192]:
            d.ellipse((u-34,v-34,u+34,v+34),outline=cream,width=3)
            d.ellipse((u-4,v-4,u+4,v+4),fill=coral)
    for u in [34,477]:
        d.arc((u-28,100,u+28,156),-90 if u==34 else 90,90 if u==34 else 270,cream,3)
    d.ellipse((206,78,306,178),navy,cream,4)
    d.ellipse((214,86,298,170),outline=coral,width=2)
    d.polygon([(257,93),(239,131),(252,131),(243,162),(276,119),(261,119),(273,93)],gold)
    a=np.array(im).astype(float)+R.normal(0,2.6,x.shape)[...,None]
    return img(wet(a,x,y,.64))
def panel():
    x,y=mesh(128,128)
    a=mix([18,59,78],[89,144,156],sat(.47+.25*fnoise(x,y,3,6)))
    a[(x%24<2)|(y%24<2)]*=.75
    a+=((x+y*2)%139<9)[...,None]*18
    im=img(a);d=ImageDraw.Draw(im)
    d.rectangle((0,0,127,127),outline=(28,38,48),width=8)
    d.rectangle((1,1,126,126),outline=(116,128,130),width=2)
    for u in range(10,120,21):
        for v in (4,123):
            d.ellipse((u-1,v-1,u+1,v+1),(168,177,167))
            d.ellipse((v-1,u-1,v+1,u+1),(168,177,167))
    for k in range(10):
        u,v=72,54;angle=k*.628
        for _ in range(8):
            angle+=R.uniform(-.44,.44)
            p,q=u+cos(angle)*R.uniform(4,11),v+sin(angle)*R.uniform(3,10)
            if min(p,q)<9 or max(p,q)>119:break
            d.line((u+1,v,p+1,q),(31,61,67));d.line((u,v,p,q),(182,221,232))
            u,v=p,q
    d.rectangle((17,92,110,111),fill=(237,181,65))
    label(d,64,101,'GLASS  /  04',13,(29,41,49))
    return im
font='tools/mapkit/fonts/Poppins-Bold.ttf'
def label(d,x,y,s,size,color):
    face=ImageFont.truetype(font,size)
    lo,t,r,b=d.textbbox((0,0),s,font=face)
    d.text((round(x-(lo+r)/2),round(y-(t+b)/2)),s,fill=color,font=face)
def kiosk():
    im=Image.new('RGB',(128,368),(29,39,50));d=ImageDraw.Draw(im)
    cream=(255,235,194);melon=(255,93,66);navy=(22,38,73);aqua=(81,206,185);gold=(249,187,62)
    d.rectangle((4,8,123,345),outline=(91,112,113),width=2)
    d.rectangle((9,14,118,339),fill=navy,outline=cream,width=2)
    d.rectangle((12,17,115,119),fill=melon)
    label(d,64,34,'JUSTINCON',16,navy);label(d,64,62,'SUMMER',21,cream);label(d,64,94,'JAM',39,cream)
    for k in range(11):d.line((12,126+6*k,115,126+6*k),fill=(40,71+6*k,112),width=2)
    d.ellipse((29,137,99,207),fill=gold)
    d.polygon([(12,194),(41,182),(67,194),(110,175),(115,183),(115,232),(12,232)],aqua)
    # High top roller skate.
    d.polygon([(32,154),(63,154),(69,176),(90,183),(100,200),(31,200)],cream,outline=navy,width=3)
    d.polygon([(33,161),(60,161),(62,168),(33,168)],melon)
    for j in range(3):d.line((52+4*j,173+4*j,65+4*j,173+4*j),navy,2)
    d.line((28,202,99,202),navy,5)
    for u in (41,84):
        d.ellipse((u-11,199,u+11,221),melon,navy,3);d.ellipse((u-3,207,u+3,213),cream)
    label(d,64,251,'SKATE',26,gold);label(d,64,277,'NIGHT',26,cream)
    d.rectangle((12,297,115,336),fill=aqua);label(d,64,316,'7 PM',24,navy)
    for u in [5,122]:
        for v in [5,353]:d.ellipse((u-2,v-2,u+2,v+2),fill=(170,170,150))
    return im
def weather_tv(mode,f):
    im=Image.new('RGB',(128,96),(15,33,62));d=ImageDraw.Draw(im)
    if mode=='NEWS':
        d.rectangle((0,0,127,20),fill=(189,45,32));label(d,64,10,'STORM WATCH',15,'white')
        label(d,65,39,'HEAVY RAIN',18,(255,206,84)); label(d,64,61,'STAY IN. PLAY LAN.',11,'white')
        d.rectangle((0,76,127,95),fill=(222,58,38))
        label(d,64-f*2,85,'FLINT ST.   /   83 F',12,'white')
    else:
        for i in range(7):d.line((i*20,0,i*20,95),(51,76,95));d.line((0,i*16,127,i*16),(51,76,95))
        for j,col in enumerate([(28,119,73),(49,173,81),(233,186,55),(209,63,47)]):
            for i in range(7):
                u=10+f*4+6*i;v=80-12*i;r=21-5*j+int(3*sin(i))
                d.ellipse((u-r,v-r,u+r,v+r),fill=col)
        d.rectangle((0,0,127,18),fill=(18,26,46));label(d,64,9,'RADAR     83 F',15,'white')
        d.rectangle((62,49,66,53),fill='white')
    return im.resize((64,48),Image.Resampling.LANCZOS)
def mip(name,im):
    assert len(name)<16 and im.width%16==im.height%16==0
    pal=im.convert('RGB').quantize(256,method=Image.Quantize.MEDIANCUT,dither=Image.Dither.NONE)
    palbytes=bytes(pal.getpalette()).ljust(768,b'\0')
    layers=[pal.tobytes()]
    for i in [2,4,8]:
        layers.append(im.resize((im.width//i,im.height//i),Image.Resampling.BOX).quantize(palette=pal,dither=Image.Dither.NONE).tobytes())
    data=pack('<16s6I',name.encode(),im.width,im.height,*[40+sum(map(len,layers[:i])) for i in range(4)])+b''.join(layers)+pack('<H',256)+palbytes
    return data.ljust((len(data)+3)//4*4,b'\0')
def write_wad(src,out):
    raw=src.read_bytes();n,index=unpack_from('<ii',raw,4);lumps={}
    for k in range(n):
        pos,size,_,_,tag=unpack_from('<iii4s16s',raw,index+32*k)
        name=tag.split(b'\0')[0].decode()
        if name not in ('OUT_SND2','OUT_GRVL1','OUT_GRVL2','PINEXMAS','XMASSTAR','SNOWMAN'):
            lumps[name]=raw[pos:pos+size]
    mats={'OUT_SND1':lawn(),'OUT_DIRT1':lawn(True),'JC_PAVERS':concrete(),'JC_ROOF':concrete(True),
          'PINE':foliage(),'JC_HEDGE':foliage(True),'C1A0_LABFLR':court(),'RINK_THIN':panel(),'JC_JAM':kiosk(),**road()}
    for name in lumps:
        if re.fullmatch(r'\+[0-9]TV_(NEWS|WTHR)',name):
            mats[name]=weather_tv(name[-4:],int(name[1]))
    mats['NEWSCAST']=weather_tv('NEWS',0).resize((128,64),Image.Resampling.LANCZOS)
    import detail
    mats['OUT_GRSS1']=mats.pop('OUT_SND1')
    lumps.pop('OUT_SND1',None)
    mats.update(detail.art())
    mats.update(detail.rolling(detail.drains(mats.pop('JC_STREET'))))
    for name,im in mats.items():lumps[name]=mip(name,im)
    ofs=12;entries=[]
    for name,blob in lumps.items():
        entries.append(pack('<iiiBBBB16s',ofs,len(blob),len(blob),67,0,0,0,name.encode()))
        ofs+=len(blob)
    out.write_bytes(pack('<4sii',b'WAD3',len(entries),ofs)+b''.join(lumps.values())+b''.join(entries))
    print('Materials:',len(mats),'custom maps in',len(entries),'WAD entries')
