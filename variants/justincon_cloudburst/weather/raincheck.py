"""Validate the actual encoded .mdl files, including interpolated frames."""
import argparse
import struct
import numpy as np
import re
from pathlib import Path
from rain import SHELTERS,CABIN
from collections import Counter,defaultdict
parser=argparse.ArgumentParser(description=__doc__)
parser.add_argument('directory',type=Path,help='path to valve/models/justincon_wx')
d=parser.parse_args().directory
expected={f'{s}{x}{y}.mdl' for s in ('c','air','g') for x in range(8)
          for y in range(4) if s!='air' or x>=2}
assert {p.name for p in d.glob('*.mdl')} >= expected, 'missing weather models'
out=Counter()
counts=Counter()
angles=defaultdict(list)
speeds=defaultdict(list)
heights=defaultdict(list)
samples=[];velocity=[]
for p in sorted(d.glob('*.mdl')):
 m=re.fullmatch('(air|c|g)([0-7])([0-3])',p.stem)
 if not m:continue
 layer=m.group(1)
 air=layer=='air'
 assert p.name in expected
 origin=np.array([-2760+624*int(m.group(2)),-1104+736*int(m.group(3)),890 if air else 496])
 b=p.read_bytes()
 def read(fmt,off):
  c=struct.unpack_from('<'+fmt,b,off)
  return c[0] if len(c)==1 else c
 assert b[:4]==b'IDST' and read('i',4)==10 and read('i',72)==len(b)
 assert read('64s',8).split(b'\0',1)[0].decode()==p.name
 nb,bi=read('ii',140)
 seq=read('i',168)
 fps=read('f',seq+32);n=read('i',seq+56);anim=read('i',seq+124)
 assert 0<fps<100 and n==31 and read('i',seq+36)&1
 bone=np.zeros((nb,n,3))
 for i in range(nb):
  base=bi+112*i
  assert read('i',base+32)==(0 if i>0 else -1)
  for k in range(3):
   value=read('f',base+64+4*k)
   scale=read('f',base+88+4*k)
   table=anim+i*12
   offset=read('H',table+2*k)
   if offset:
    assert read('BB',table+offset)==(n,n)
    value+=scale*np.array(read(f'{n}h',table+offset+2))
   bone[i,:,k]=value
 assert np.array_equal(bone[:,-1],bone[:,0])
 assert nb<=128
 mesh=read('i',read('i',208)+72)
 nv,vi,vp=read('3i',mesh+80)
 assert 0<nv<2048 and nv%4==0
 pos=np.frombuffer(b,'<f4',nv*3,vp).reshape(-1,1,3)
 ids=np.frombuffer(b,'u1',nv,vi)
 assert np.all(ids<nb)
 xyz=pos+bone[ids]
 lo,hi=np.array(read('6f',seq+96)).reshape(2,3)
 assert np.min(xyz-lo)>0 and np.min(hi-xyz)>0
 for off in (88,112):assert read('6f',off)==read('6f',seq+96)
 xyz=xyz.reshape(-1,4,n,3)+origin
 # For all ascending frames verify all vertices coincide for the whole
 # transition: GoldSrc will only ever interpolate a degenerate triangle.
 upward=np.diff(xyz[:,0,:,2],axis=1)>0
 for step in [0,1]:
  assert np.abs(np.diff(xyz,axis=1)[:,:,step:n-1+step,:].transpose(0,2,1,3)[upward]).max()==0
 # Average the three near vertices of a drop. The taper has an exactly
 # symmetric cross section, apart from quantization of each translation.
 tips=xyz[:,:3].mean(1)
 delta=np.diff(tips,axis=1)[~upward]
 assert (delta[:,0]>0).all() and (delta[:,1]<0).all() and (delta[:,2]<0).all()
 theta=np.degrees(np.arctan2(np.linalg.norm(delta[:,:2],axis=1),-delta[:,2]))
 if layer=='g':assert theta.min()>=30 and theta.max()<=35
 else:assert theta.min()>=8.7 and theta.max()<=14.35
 angles[layer].extend(theta.tolist())
 speeds[layer].extend((-delta[:,2]*fps).tolist())
 velocity.extend((-delta[:,2]*fps).tolist())
 tail=xyz[:,3]-tips
 lengths=tail[...,2][tail[...,2]>0]
 assert lengths.min()>=(19 if layer=='g' else 14)-.04
 assert lengths.max()<=(29 if layer=='g' else 24)+.04
 heights[layer].extend(lengths.tolist())
 counts[layer]+=nv//4
 # Interpolating between two consecutive vertex positions can pass no
 # farther than a closed box enclosing both complete poses.
 for masks in [SHELTERS] if not air else []:
  lo=xyz.min(1);hi=xyz.max(1)
  lo=np.minimum(lo[:,:-1],lo[:,1:]).reshape(-1,3)
  hi=np.maximum(hi[:,:-1],hi[:,1:]).reshape(-1,3)
  for a,b1,c,d1,z in masks:
   if c<lo[:,0].min() or d1<lo[:,1].min() or a>hi[:,0].max() or b1>hi[:,1].max():continue
   touches=(lo[:,0]<c)&(hi[:,0]>a)&(lo[:,1]<d1)&(hi[:,1]>b1)&(lo[:,2]<z)
   if np.any(touches&~upward.ravel()):print('ROOF',p,a,b1,c,d1,z,np.sum(touches&~upward.ravel()))
   out['roof violations']+=np.sum(touches&~upward.ravel())
 if air:
  lowz,highz=xyz[...,2].min(1),xyz[...,2].max(1)
  inband=(np.minimum(lowz[:,:-1],lowz[:,1:])<=924)&(np.maximum(highz[:,:-1],highz[:,1:])>=820)
  inband&=~upward
  for a,b1,dx,dy,length in CABIN:
   xx=xyz[:,:,:,0]-a;yy=xyz[:,:,:,1]-b1
   u=xx*dx+yy*dy;v=yy*dx-xx*dy
   def low(c):
    m=c.min(1);return np.minimum(m[:,:-1],m[:,1:])
   def high(c):return -low(-c)
   touch=(low(u)<length+300)&(high(u)>-300)&(low(v)<78)&(high(v)>-78)
   out['cabin violations']+=np.sum(touch&inband)
   if np.any(touch&inband):print('CABIN',p,a,b1,dx,dy,length,np.sum(touch&inband))
 assert 0<np.min(xyz[...,2]) and np.max(xyz[...,2])<1100
 out['drops']+=nv//4
 out['vertices']+=nv
 out['models']+=1
 out['geometry frames']+=nv//4*(n-1)
 samples.append((fps,nb,n,nv))
print(out)
assert not out['roof violations'] and not out['cabin violations']
assert out['models']==len(expected)
for layer in ('c','air','g'):
 print(layer,counts[layer],'drops')
 for unit,values in [('slant from vertical',angles),('vertical length',heights),('fall speed',speeds)]:
  arr=values[layer]
  print(f'  {unit}, min/mean/max: {min(arr):.2f} / {np.mean(arr):.2f} / {max(arr):.2f}')
for layer,original in [('c',14359),('air',7404),('g',14359)]:
 ratio=counts[layer]/original
 assert .90<=ratio<=1 if layer=='g' else .45<=ratio<=.50
print('min,mean,max fps,bones,frames,verts:',np.min(samples,axis=0),np.mean(samples,axis=0),np.max(samples,axis=0))
print('fall speeds units per second:',np.min(velocity),np.mean(velocity),np.max(velocity))
