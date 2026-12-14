"""A summer shelf cloud photographed from inside the rain shaft.
All scales here are angular. Sample in sky directions so the cube edges agree.
"""
from pathlib import Path
import struct
import numpy as np

# A rotated lattice changes orientation each octave to keep the cloud forms soft.
def noise(a,b,seed):
    rng=np.random.default_rng(seed)
    grid=rng.standard_normal((512,512),dtype=np.float32)
    i=np.floor(a).astype(np.int32)
    j=np.floor(b).astype(np.int32)
    x=a-i.astype(np.float32); y=b-j.astype(np.float32)
    u=x*x*(3-2*x); v=y*y*(3-2*y)
    ix=i&511; nx=(i+1)&511; iy=j&511; ny=(j+1)&511
    return (grid[iy,ix]*(1-u)+grid[iy,nx]*u)*(1-v)+(grid[ny,ix]*(1-u)+grid[ny,nx]*u)*v

def fbm(a,b,seed,n=6,falloff=.565):
    f=0
    for k in range(n):
        f=f+noise(a,b,seed+k)*falloff**k
        a,b=a*1.74-b*1.07,b*1.74+a*1.07
    return f

def smooth(a,b,t):
    u=np.clip((t-a)/(b-a),0,1)
    return u*u*(3-2*u)

def mix(a,b,t):
    u=t[...,None]
    return np.asarray(a,dtype=np.float32)*(1-u)+np.asarray(b,dtype=np.float32)*u

def tint(col,t):
    return np.asarray(col,dtype=np.float32)*t[...,None]

def sky(x,y,z):
    # One cloud break in the WNW, over the shops. Set the sun above the hills.
    w=-.956*x+.29337*y
    n=.29337*x+.956*y
    day=np.exp(-3.3*(1-w))
    sun=np.exp(-38*(1-.9694*w-.2455*z))
    above=np.maximum(z,0)
    u=n/(above+.31); v=w/(above+.31)
    # Low bank across the horizon. Narrow belts of pale apricot pass beneath the shelf.
    horizon=mix((124,148,164),(67,101,139),smooth(.08,.46,z))
    horizon+=tint((133,37,-14),day)
    horizon+=tint((72,66,31),sun)
    high=fbm(u*3.5,v*6,21,n=6)
    haze=smooth(.03,.16,z)
    horizon+=tint((22,21,24),haze*high)
    thin=smooth(-.45,.38,high)
    horizon=mix(horizon,mix((76,94,128),(180,123,122),day),.49*thin)
    # Roll cloud. Its inner relief follows progressively nearer condensation layers.
    warp=fbm(2.7*u,2.7*v,81,n=5)
    du=u+.041*warp
    dv=v+.065*fbm(3.4*u,3.0*v,95,n=5)
    mass=fbm(du*2.6,dv*3.6,10,n=7)
    wisps=fbm(du*6.5,dv*12,39,n=6)
    relief=mass+.23*wisps
    base=.113+.204*day+.035*np.sin(n*9.2+w*3.4)
    top=z-base+.051*relief
    cover=smooth(-.021,.018,top)
    edge=np.exp(-np.abs(top)*24)
    fill=np.clip(.47+.22*relief+.12*wisps,0,1)
    cloud=mix((27,37,57),(92,112,137),fill)
    cloud+=tint((18,21,25),edge)
    cloud+=tint((126,63,25),day*(.85*edge+.52*np.exp(-np.abs(top)*6)))
    cloud+=tint((74,66,49),sun*(.32+edge))
    sky=mix(horizon,cloud,cover)
    # Closer dark scallops underneath the shelf.
    roll=fbm((du-.04*wisps)*2.1,(dv+.04*warp)*3.4,52,n=7)
    grain=fbm(u*11,v*14,67,n=5)
    weight=roll+.43*grain
    rollcover=smooth(-.14,.7,weight)*smooth(.06,.18,z-base+.036*weight)
    low=mix((25,35,56),(55,73,96),np.clip(.56-.18*weight+.18*grain,0,1))
    low+=tint((82,39,20),day*np.exp(-np.abs(z-base)*5))
    sky=mix(sky,low,rollcover*.89)
    # Fine diagonal shafts of rain crossing the distant horizon. Cylinder coordinates
    # use two projections to avoid seams at north and south.
    mist=fbm(5*n+.75*z,4*w,100,n=4)
    shaft=fbm(62*n+8*z,65*w-4*z,118,n=4)
    curtain=smooth(-.6,.95,mist+.35*shaft)*smooth(.48,.04,z)*(.75-.23*day)
    veil=mix((79,101,130),(233,160,122),day)
    veil+=tint((5,6,7),shaft)
    sky=mix(sky,veil,curtain)
    sky=mix(sky,(81,99,114),smooth(.17,-.08,z)*.94)
    return sky

def generate(prefix: Path):
    prefix=Path(prefix)
    prefix.parent.mkdir(parents=True,exist_ok=True)
    axis=np.linspace(-1.,1.,256,dtype=np.float32)
    s,t=np.meshgrid(axis,-axis)
    unit=np.ones_like(s)
    d=1/np.sqrt(1+s*s+t*t)
    for face,vec in {'rt':(unit,-s,t),'lf':(-unit,s,t),'bk':(s,unit,t),'ft':(-s,-unit,t),
                     'up':(-t,-s,unit),'dn':(t,-s,-unit)}.items():
        c=sky(*(q*d for q in vec))
        rows=np.clip(c+.5,0,255).astype('uint8')
        header=struct.pack('<BBB9xHHBB',0,0,2,256,256,24,0)
        Path(str(prefix)+face+'.tga').write_bytes(header+rows[::-1,:,::-1].tobytes())
