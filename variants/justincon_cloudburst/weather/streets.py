"""Separate wet asphalt from its animated droplet rings in a WAD3 archive."""
from pathlib import Path
from struct import pack, unpack_from
import re
import numpy as np
from PIL import Image

def mip(name,im):
    pal=im.quantize(256,method=Image.Quantize.MEDIANCUT,dither=Image.Dither.NONE)
    palette=bytes(pal.getpalette()).ljust(768,b'\0')
    layers=[pal.tobytes()]
    for scale in [2,4,8]:
        small=im.resize((im.width//scale,im.height//scale),Image.Resampling.BOX)
        layers.append(small.quantize(palette=pal,dither=Image.Dither.NONE).tobytes())
    data=pack('<16s6I',name.encode(),im.width,im.height,*[40+sum(map(len,layers[:i])) for i in range(4)])+b''.join(layers)+pack('<H',256)+palette
    return data.ljust((len(data)+3)//4*4,b'\0')

def wad(old,out):
    data=old.read_bytes()
    n,idx=unpack_from('<ii',data,4)
    lumps={}; roads=[]
    for k in range(n):
        p,size,_,_,tag=unpack_from('<iii4s16s',data,idx+k*32)
        name=tag.split(b'\0')[0].decode()
        raw=data[p:p+size]
        if not re.fullmatch(r'\+[0-7]JC_STREET',name):
            lumps[name]=raw
            continue
        w,h,off,_,_,ofs=unpack_from('<6I',raw,16)
        assert (w,h)==(512,256)
        colors=np.frombuffer(raw,np.uint8,count=768,offset=ofs+w*h//64+2).reshape(-1,3)
        roads.append(colors[np.frombuffer(raw,np.uint8,count=w*h,offset=off).reshape(h,w)])
    assert len(roads)==8
    # Reject moving highlights, keep road paint, grains, reflections, drain grates and leaf litter.
    road=np.median(np.stack(roads),axis=0).astype(np.uint8)
    lumps['JC_WETROAD']=mip('JC_WETROAD',Image.fromarray(road))
    # Animated additive highlights. Only the blue puddles receive ringlets.
    r=np.random.default_rng(6386)
    reflected=(road[:,:,2].astype(int)-road[:,:,0]>22)&(road[:,:,2]>81)
    frames=np.zeros((8,h,w))
    for x,y in r.integers([11,22],[w-11,h-22],(360,2)):
        if not reflected[y,x] or abs(y-h/2)<9:continue
        phase=r.integers(0,8)
        rr=np.hypot(*np.mgrid[-10:11,-10:11])
        size=r.uniform(1.1,1.75)
        for k in range(6):
            ring=120*(1-.154*k)*np.exp(-((rr-1-k*size)*1.22)**2)
            frames[(phase+k)%8,y-10:y+11,x-10:x+11]+=ring
    for i,field in enumerate(frames):
        tag='+'+str(i)+'WX_RINGS'
        rgb=np.minimum((field*reflected)[...,None]*[.74,.90,1.0],255).astype('uint8')
        lumps[tag]=mip(tag,Image.fromarray(rgb))
    entries=[];pos=12
    for name,blob in lumps.items():
        entries.append(pack('<iiiBBBB16s',pos,len(blob),len(blob),67,0,0,0,name.encode()))
        pos+=len(blob)
    out.write_bytes(pack('<4sii',b'WAD3',len(entries),pos)+b''.join(lumps.values())+b''.join(entries))

def overlays(src):
    # All upper planes of the old street brushes are at z=0. Merge rectangular
    # neighbours only if their shared edge and projections agree exactly.
    items=[]
    for b in re.findall(r'\{\n\( [^{}]+\}',src):
        if ' +0JC_STREET ' not in b:continue
        faces=b.splitlines()[1:-1]
        assert len(faces)==6
        proj=faces[0].split('+0JC_STREET ')[1]
        z,_,y2,y1,x2,x1=[int(float(f.split()[i+1])) for f,i in zip(faces,[2,2,1,1,0,0])]
        assert z==0
        items.append((x1,y1,x2,y2,proj))
    assert len(items)==29
    def area(rects):return sum((r-l)*(t-b) for l,b,r,t,_ in rects)
    initial=area(items)
    while True:
        for i,(x,y,r,t,uv) in enumerate(items):
            for j,(a,b,c,d,uv2) in enumerate(items):
                if uv==uv2 and ((a==r and b==y and d==t) or (b==t and a==x and c==r)):
                    items[i]=(x,y,c,d,uv)
                    items.pop(j)
                    break
            else:continue
            break
        else:break
    assert area(items)==initial
    groups={}
    for x,y,r,t,uv in items:
        key=('neiman' if r<=-1152 else 'north' if y>=448 else 'south' if t<=-448 else 'west' if r<0 else 'east')
        null='NULL [ 1 0 0 0 ] [ 0 -1 0 0 ] 0 1 1'
        side1='NULL [ 1 0 0 0 ] [ 0 0 -1 0 ] 0 1 1'
        side2='NULL [ 0 1 0 0 ] [ 0 0 -1 0 ] 0 1 1'
        # Non-solid, one unit above the asphalt. The road itself stays in worldspawn.
        g=f'''{{
( 0 256 1 ) ( 0 0 1 ) ( -256 0 1 ) +0WX_RINGS {uv}
( 0 -256 -3 ) ( 0 0 -3 ) ( -256 0 -3 ) {null}
( 256 {t} 0 ) ( 0 {t} 0 ) ( 0 {t} -256 ) {side1}
( -256 {y} 0 ) ( 0 {y} 0 ) ( 0 {y} -256 ) {side1}
( {r} -256 0 ) ( {r} 0 0 ) ( {r} 0 -256 ) {side2}
( {x} 256 0 ) ( {x} 0 0 ) ( {x} 0 -256 ) {side2}
}}
'''
        groups.setdefault(key,[]).append(g)
    print('Puddle overlay groups:',{k:len(v) for k,v in groups.items()})
    return ''.join('{\n"classname" "func_illusionary"\n"targetname" "wx_ripple"\n"zhlt_noclip" "1"\n"rendermode" "5"\n"renderamt" "0"\n'+''.join(v)+'}\n' for v in groups.values())
