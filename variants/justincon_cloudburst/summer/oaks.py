"""Two summer oak crowns for the hills. Vertex paint is stored in a 256-tone model palette."""
from pathlib import Path
from struct import pack,pack_into
from math import sin,cos,pi
from random import Random
import numpy as np

def unit(v):
    return v/np.linalg.norm(v)

def _oak(k):
    r=Random(13331+k)
    u=r.uniform
    def point(a,l,z):
        return np.array([l*cos(a),l*sin(a),z])
    points=[];faces=[]
    sun=unit(np.array([-.62,.15,.85]))
    def vertex(p):
        points.append(p)
        return len(points)-1
    def tri(i,j,l,bark,bias):
        a,b,c=points[i],points[j],points[l]
        norm=unit(np.cross(b-a,c-a))
        level=.23+.49*np.dot(norm,sun)+bias+u(-.075,.075)
        if bark: tone=200+round(51*min(1,max(0,level+.07)))
        else:
            level+=.18*(a[2]+b[2]+c[2]-570)/240
            tone=round(194*min(1,max(0,level)))
        faces.append((i,j,l,tone))
    def link(lo,hi,bark,bias):
        for i in range(len(lo)):
            j=(i+1)%len(lo)
            tri(lo[i],lo[j],hi[j],bark,bias)
            tri(lo[i],hi[j],hi[i],bark,bias)
    def branch(start,end,r0,r1):
        direction=unit(end-start)
        v=unit(np.cross(direction,np.array([.29,.91,-.1])))
        w=np.cross(direction,v)
        base=[v*cos(i*2*pi/5)+w*sin(i*2*pi/5) for i in range(5)]
        link([vertex(start+b*r0) for b in base],[vertex(end+b*r1) for b in base],True,.05)
    def crown(p,rx,ry,rz,bias):
        phase=u(0,2*pi)
        def v(a,s,z):
            q=s*u(.84,1.16)
            return vertex(p+np.array([rx*q*cos(a),ry*q*sin(a),rz*(z+u(-.14,.14))]))
        n=6
        rows=[[v(phase+i*2*pi/n+j*.38,s,z) for i in range(n)] for j,(s,z) in enumerate([(.78,-.52),(1,.03),(.77,.58)])]
        bot=v(phase,.14,-.89);top=v(phase+.8,.24,1)
        for i in range(n):
            j=(i+1)%n
            tri(bot,rows[0][j],rows[0][i],False,bias)
            tri(top,rows[2][i],rows[2][j],False,bias)
        link(rows[0],rows[1],False,bias)
        link(rows[1],rows[2],False,bias)
    a=point(0,0,-60);b=point(.7,4,49);c=point(2,6,101);d=point(4,11,164);e=point(2,18,242)
    for start,end,r0,r1 in [(a,b,18,13),(b,c,14,11),(c,d,12,8),(d,e,9,4)]:
        branch(start,end,r0,r1)
    phase=u(0,2*pi)
    for i in range(8):
        angle=phase+i*2*pi/8+u(-.15,.15)
        bend=point(angle+u(-.4,.4),u(40,67),u(113,161))
        origin=b+(c-b)*u(.47,1.22)
        branch(origin,bend,8,5)
        tip=point(angle,u(94,132) if not k else u(74,108),u(146,190))
        branch(bend,tip,5.5,2.6)
        fork=point(angle+.39,u(69,96),u(192,226))
        branch(bend,fork,4,2.5)
        branch(d,fork,4.5,2.1)
        crown(tip,u(39,59),u(40,63),u(32,46),u(-.17,.052))
        crown(fork,u(52,72),u(56,74),u(39,54),u(-.08,.12))
        if i%2==k:
            small=tip+point(angle+.7,40,u(-13,17))
            crown(small,32,34,28,u(-.03,.08))
    for i in range(5):
        t=phase+i*2*pi/5
        crown(point(t,u(30,68),u(231,256)),u(55,76),u(57,77),u(39,52),u(-.05,.085))
    crown(e+[0,0,19],59,65,48,0)
    pts=np.array(points)
    pts[:,:2]*=1.14 if k else 1.
    pts[pts[:,2]>0,2]*=[300.,370.][k]/pts[:,2].max()
    ramp=np.zeros((256,3))
    dark,mid,light=([(14,44,35),(40,89,49),(101,141,58)],[(18,48,33),(55,99,47),(118,145,57)])[k]
    ramp[:98]=np.linspace(dark,mid,98);ramp[98:195]=np.linspace(mid,light,97)
    ramp[200:252]=np.linspace((38,27,25),(103,74,53),52)
    return _studio(f'oak{k}.mdl',pts,faces,ramp)

def _studio(name,verts,faces,pal):
    nv=len(verts)
    assert nv<2048
    limits=np.array([verts.min(axis=0)-1,verts.max(axis=0)+1]).ravel()
    buf=bytearray(244)
    def block(n):
        s=len(buf);buf.extend(bytes(n));return s
    def put(at,fmt,*values):
        pack_into('<'+fmt,buf,at,*values)
    def pad():
        block(-len(buf)%4)
    put(0,'4si64s',b'IDST',10,name.encode())
    put(88,'12f',*limits,*limits)
    bone=block(112);put(140,'ii',1,bone);put(bone,'32s8i',b'trunk',-1,0,*([-1]*6))
    seq=block(176);put(164,'ii',1,seq)
    put(seq,'32sfi',b'still',1,1);put(seq+56,'i',2);put(seq+96,'6fi',*limits,1)
    sg=block(104);put(172,'ii',1,sg);put(sg,'32s',b'default')
    put(seq+124,'i',block(12))
    tex=block(80);put(180,'ii',1,tex);put(tex,'64s3i',b'canopy.bmp',4,256,16)
    put(192,'3i',1,1,block(2));pad()
    bp=block(76);mod=block(112);put(204,'ii',1,bp)
    put(bp,'64siii',b'oak',1,1,mod)
    info=block(nv);pad();ninfo=block(nv);pad()
    vp=len(buf);buf.extend(verts.astype('<f4').tobytes())
    nptr=len(buf);buf.extend(pack('<3f',0,0,1)*nv)
    tris=0;cmd=len(buf)
    for start in range(0,len(faces),48):
        strip=[]
        for a,b,c,t in faces[start:start+48]:
            if strip:strip.extend([strip[-1],(a,t)])
            strip.extend([(a,t),(b,t),(c,t),(a,t)])
        buf.extend(pack('<h',len(strip)));tris+=len(strip)-2
        for idx,t in strip:buf.extend(pack('<4h',idx,idx,t,8))
    assert tris<20000
    block(2);pad()
    mesh=block(20);put(mesh,'5i',tris,cmd,0,nv,0)
    put(mod,'64sif8i',b'oak',0,float(np.linalg.norm(verts,axis=1).max()),1,mesh,nv,info,vp,nv,ninfo,nptr)
    put(188,'i',len(buf));put(tex+76,'i',len(buf))
    buf.extend(bytes(range(256))*16);buf.extend(pal.astype('uint8').tobytes())
    put(72,'i',len(buf))
    return buf

def generate(outdir:Path):
    outdir=Path(outdir)
    outdir.mkdir(exist_ok=True,parents=True)
    for i in range(2):(outdir/f'oak{i}.mdl').write_bytes(_oak(i))
