"""Two independent rain layers for the stock GoldSrc studio renderer.

The c and air meshes maintain a thin shower. The g meshes add a stronger
crosswind and more drops at street level. A series of groups falls at
different phases. Each drop has four bones, shared by all drops in a group.
During reset all four converge to a point so interpolated frames never show
the return trip. Strip breaks are joined with degenerate triangles.
"""
from pathlib import Path
from math import cos,sin,pi,hypot,radians,tan
from random import Random
from struct import pack,pack_into
import numpy as np

def _shelters():
    # World-space roof edges, porches, walkways, awnings and service doors.
    areas = [(-2560,200,-2144,552,144),(-2560,200,-2144,216,184),
             (-2552,160,-2152,200,124),(-2112,200,-1872,696,134),
             (-2112,200,-1872,216,172),(-1840,232,-1168,744,160),
             (-1840,232,-1168,248,236),(-1556,188,-1388,232,130),
             (-2306,-442,-2238,-374,230),(-2572,-792,-2228,-368,136),
             (-2240,-708,-2220,-632,100),(1280,448,1600,704,144),
             (1280,-704,1600,-448,144),(1256,-280,1752,280,144),
             (1228,-76,1280,76,165)]
    for s in [-1,1]:
        def area(x,y,X,Y,z):
            areas.append((x,min(y*s,Y*s),X,max(y*s,Y*s),z))
        for x in [-1152,-384,384,1152]:
            area(x-280,808,x+280,1304,288 if x==-384 else 144)
            area(x-76,780,x+76,832,165)
        for x in [-768,0,768]:
            area(x-128,1024,x+128,1088,144)
        area(1312,704,1376,832,144)
        area(1408,256,1472,448,144)
    return sorted(areas,key=lambda r:-r[4])

def _cabin():
    # Each oriented rectangle includes the *entire* motion along one track
    # segment, plus the cabin length and turn allowance at both endpoints.
    points=[]
    for i in range(24):
        a=-pi/2+2*pi*i/24
        x,y=round(800*cos(a)),round(480*sin(a))
        if i<=2 or i>=22:y=-480
        if 10<=i<=14:y=480
        points.append((x,y))
    rects=[]
    for (x,y),(X,Y) in zip(points,points[1:]+points[:1]):
        length=hypot(X-x,Y-y)
        rects.append((x,y,(X-x)/length,(Y-y)/length,length))
    return rects

SHELTERS=_shelters()
CABIN=_cabin()

def _floor(x,y,dx,dy):
    # x,y at z=0. Follow the wind backwards. A conservative swept test
    # includes the full streak throughout its drop, even at eave edges.
    # A 29-unit tail and one 21-unit frame step can straddle an eave.
    # Extend each upwind bound by their projected travel plus rounding.
    pad_x,pad_y=max(14,52*dx+1),max(14,-52*dy+1)
    for a,b,c,d,z in SHELTERS:
        if x>=a-14 and x-dx*z<=c+pad_x and y<=d+14 and y-dy*z>=b-pad_y:
            return z
    return 0

def _airspace(x,y):
    # x,y at flight altitude. Pad for yaw during turns, wind travel
    # within the cabin layer, and nose, including the cockpit ramp.
    for a,b,dx,dy,length in CABIN:
        u,v=x-a,y-b
        if abs(v*dx-u*dy)<126 and -340 < u*dx+v*dy < length+346:
            return True
    return False

def _cell(name,origin,seed,air,gust=False):
    assert not (air and gust)
    rand=Random(seed)
    U=rand.uniform
    n=30
    # Each track contains the end frame again for continuous interpolation.
    bands=([(626,1089,16),(626,807,7),(939,1089,6)] if air else
           [(0,641,14),(144,641,7),(228,641,4),(288,641,4)])
    bones=[np.zeros((n+1,3))]
    groups=[]
    phases=list(range(n));rand.shuffle(phases)
    positions=[];ids=[];shade=[]
    cycle=U(.41,.48) if air else U(.49,.57) if gust else U(.55,.64)
    for lower,upper,count in bands:
        bucket=[]
        for k in range(count):
            # Direction = horizontal displacement per unit of fall.
            if gust:
                # Stay downwind of the drizzle, with a little angular spread
                # between groups. Both trajectory and streak use this slope.
                slope=tan(radians(U(30.1,34.9)))
                bearing=radians(U(-37,-25))
                dx,dy=slope*cos(bearing),slope*sin(bearing)
                length=U(19,29)
                thickness=U(.43,.70)
            else:
                dx,dy=U(.134,.214),U(-.135,-.078)
                length=U(14,24)
                thickness=U(.42,.69)
            yaw=U(0,2*pi)
            # An elongated tetrahedron tapers to a fine trailing point.
            shape=[(thickness*cos(yaw+j*2*pi/3),thickness*sin(yaw+j*2*pi/3),0)
                   for j in range(3)]
            shape.append((-dx*length,-dy*length,length))
            # Roof and air bands repeat an integer number of times per
            # model cycle, keeping speeds close to the street layer's.
            travel=upper-lower-length-22
            waves=min(3,max(1,round((590 if not air else 430)/travel)))
            per=n//waves
            phase=phases.pop()
            step=(np.arange(n+1)+phase)%per
            rise=(1-step/(per-1))*travel
            track=rise[:,None]*np.array([-dx,-dy,1])
            open_=(step!=0)&(step!=per-1)
            bucket.append((len(bones),dx,dy,travel,length))
            for v in shape:bones.append(track+open_[:,None]*v)
        groups.append(bucket)
    # Sampling in the plane z=300 (z=872 for high cells) avoids tile seams:
    # each cell supplies its own rain, even across its downwind boundary.
    def add(group,x,y,bottom,upper):
        b,dx,dy,travel,L=group
        z0=bottom+U(1.2, min(18,upper-bottom-travel-L-1))
        p=(x-dx*z0-origin[0],y-dy*z0-origin[1],z0-origin[2])
        intensity=rand.randint(11,30)
        positions.extend([p]*4)
        ids.extend(range(b,b+4))
        shade.extend([intensity]*3+[1])
    # Original sampling budgets were 320 aloft and 488 at street level.
    # Take just under half for drizzle. A full gust contributes a second
    # independent field, never exceeding 2,048 vertices per model.
    for _ in range(153 if air else 476 if gust else 234):
        sx=origin[0]+U(-312,312)
        sy=origin[1]+U(-368,368)
        if air:
            # Split columns through the flight path into two independent
            # bands, keeping rain above and below the moving cabin.
            if _airspace(sx,sy):
                if rand.random()<.25:continue
                which=1 if rand.random()<.55 else 2
            else:which=0
            g=rand.choice(groups[which]);b,dx,dy,_,_=g
            add(g,sx+872*dx,sy+872*dy,*bands[which][:2])
        else:
            # Each group has a different slope. Re-evaluate cover on
            # changing group so no trajectory crosses a higher roof.
            which=0
            while True:
                g=rand.choice(groups[which]);b,dx,dy,_,_=g
                x,y=sx+300*dx,sy+300*dy
                floor=_floor(x,y,dx,dy)
                if floor<=bands[which][0]:break
                which+=1
            if rand.random() < bands[which][0]/640:continue
            add(g,x,y,bands[which][0],641)
    return _mdl(name,np.asarray(bones),n/cycle,positions,ids,shade)

def _mdl(name,bones,fps,positions,ids,shade):
    # GoldSrc v10. One sequence, one texture, one bodypart and one mesh.
    nb,nf,_=bones.shape
    nv=len(ids)
    assert nb<128 and 0<nv<2048 and nf<=255
    assert np.array_equal(bones[:,0],bones[:,-1])
    quant=np.rint(bones*32)
    assert abs(quant).max()<32768
    data=quant.astype('<i2')
    bounds=np.vstack((np.min(np.asarray(positions)+data.min(1)[ids]/32,axis=0)-1,
                      np.max(np.asarray(positions)+data.max(1)[ids]/32,axis=0)+1))
    buf=bytearray(244)
    def align():buf.extend(bytes((-len(buf))%4))
    def put(at,fmt,*args):pack_into('<'+fmt,buf,at,*args)
    def index(i):put(140+4*i,'I',len(buf))
    def block(count):
        off=len(buf);buf.extend(bytes(count));return off
    put(0,'4si64s',b'IDST',10,name.encode())
    put(88,'12f',*bounds.ravel(),*bounds.ravel())
    put(140,'I',nb);index(1)
    for i in range(nb):
        off=block(112)
        put(off,'32s8i',f'rain{i:03}'.encode(),-1 if i==0 else 0,0,*([-1]*6))
        put(off+88,'3f',1/32,1/32,1/32)
    put(164,'i',1);index(7);seq=block(176)
    put(seq,'32sfi',b'downpour',fps,1)
    put(seq+56,'i',nf);put(seq+96,'6fi',*bounds.ravel(),1)
    put(172,'i',1);index(9);put(block(104),'32s',b'default')
    put(seq+124,'I',len(buf));anim=block(nb*12)
    for i in range(1,nb):
        for j in range(3):
            at=anim+i*12
            put(at+2*j,'H',len(buf)-at)
            buf.extend(bytes([nf,nf]))
            buf.extend(data[i,:,j].tobytes())
    align()
    put(180,'i',1);index(11);tex=block(80)
    put(tex,'64s3i',b'rain.bmp',4,32,16)
    put(192,'ii',1,1);index(15);block(2);align()
    put(204,'i',1);index(17);bp=block(76);mod=block(112)
    put(bp,'64siii',b'rain',1,1,mod)
    info=len(buf);buf.extend(bytes(ids));align()
    normals=len(buf);buf.extend(bytes(ids));align()
    vi=len(buf);buf.extend(np.asarray(positions,dtype='<f4').tobytes())
    ni=len(buf);buf.extend(pack('<3f',0,0,1)*nv)
    commands=len(buf)
    # Six corners give all four faces. Two duplicate corners at each
    # connection produce zero-area triangles, keeping draw calls low.
    tri=0
    for start in range(0,nv,4*48):
        strip=[]
        for i in range(start,min(nv,start+4*48),4):
            if strip:strip.extend((strip[-1],i))
            strip.extend((i,i+1,i+2,i+3,i,i+1))
        tri+=len(strip)-2
        buf.extend(pack('<h',len(strip)))
        for v in strip:buf.extend(pack('<4h',v,v,shade[v],8))
    block(2);align()
    mesh=block(20);put(mesh,'5i',tri,commands,0,nv,0)
    put(mod,'64sif8i',b'rain',0,float(np.linalg.norm(abs(bounds).max(0))),1,mesh,nv,info,vi,nv,normals,ni)
    index(12);put(tex+76,'I',len(buf))
    buf.extend(bytes(range(32))*16)
    for i in range(256):
        a=min(1,i/31)
        buf.extend(bytes(round(c*a) for c in [118,151,179]))
    align();put(72,'I',len(buf))
    return buf

def generate(outdir:Path):
    outdir=Path(outdir);outdir.mkdir(parents=True,exist_ok=True)
    count=0
    for i in range(8):
        for j in range(4):
            for layer,offset in [('c',0),('air',5000),('g',10000)]:
                air=layer=='air'
                if air and i<2:continue
                name=f'{layer}{i}{j}.mdl'
                origin=(-2760+624*i,-1104+736*j,890 if air else 496)
                data=_cell(name,origin,531232+100*i+j+offset,air,layer=='g')
                (outdir/name).write_bytes(data)
                count+=1
    print(f'Weather: {count} animated rain cells')

if __name__=='__main__':
    import argparse
    parser=argparse.ArgumentParser(description=__doc__)
    parser.add_argument('outdir',type=Path,help='target valve/models/justincon_wx directory')
    generate(parser.parse_args().outdir)
