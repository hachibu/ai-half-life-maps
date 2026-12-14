"""Build the Summer Storm edition from the unmodified JustinCon 2026 generator output."""
from pathlib import Path
import re, struct, shutil
import materials, oaks, sky

old='justincon_2026'
name='justincon_rain'
base=Path('build')/old
root=Path('build')/name
valve=root/'valve'
md=valve/'models'/name
audio=valve/'sound'/name
for d in (md,audio,valve/'gfx/env',valve/'sprites'): d.mkdir(parents=True,exist_ok=True)

def face(line,t,u=(1,0,0,0),v=(0,-1,0,0),su=1,sv=1):
    return line.rsplit(' ) ',1)[0]+' ) '+t+' [ '+' '.join(map(str,u))+' ] [ '+' '.join(map(str,v))+f' ] 0 {su:.9g} {sv:.9g}'
def bounds(lines):
    z,t,y,b,x,l=[int(round(float(line.split()[j]))) for line,j in zip(lines,[3,3,2,2,1,1])]
    return l,b,x,y,t,z
def adjusted(lines,r):
    l,b,x,y=r
    box=lines.copy()
    for i,axis,pos in ((2,1,y),(3,1,b),(4,0,x),(5,0,l)):
        tok=lines[i].split()
        for j in range(3):tok[j*5+axis+1]=str(pos)
        box[i]=' '.join(tok)
    return box
def brush(lines):return '{\n'+'\n'.join(lines)+'\n}\n'

# Split only existing flat floor cells, and give every face a world-space projection.
# Keeping the original heights and bottoms preserves tunnels and the stepped hall ceiling.
def tile(parts,rect,style):
    u,v,s,t=rect
    out=[]
    for (l,b,x,y),orig in parts:
        a,c,e,f=max(l,u),max(b,v),min(x,s),min(y,t)
        if a>=e or c>=f:
            out.append(((l,b,x,y),orig));continue
        out.append(((a,c,e,f),style))
        for box in ((l,b,x,c),(l,f,x,y),(l,c,a,f),(e,c,x,f)):
            if box[0]<box[2] and box[1]<box[3]:out.append((box,orig))
    return out

# Independently paved shop fronts, recessed house paths, both sides of the loop and the boarding gates.
paths=[(-3040,128,-1152,192),(-3040,-192,-1152,-128),(-2580,192,-1840,209),
       (-1840,192,-1152,232),(-2584,-384,-2216,-192),
       (-1208,704,1208,760),(-1208,-760,1208,-704),
       (1152,-704,1208,704),(-1208,128,-1152,704),(-1208,-704,-1152,-128),
       (-896,400,896,448),(-896,-448,896,-400),
       (848,-400,896,400),(-896,-400,-848,400),
       (-48,198,48,400),(-48,-400,48,-198),(392,-40,848,40),
       (-896,40,-826,114),(1208,-40,1280,40),(1208,470,1280,680),(1208,-680,1280,-470)]
for cx in (-1152,-384,384,1152):
    paths.extend([(cx-40,760,cx+40,832),(cx-40,-832,cx+40,-760)])
def ground(lines,t):
    l,b,x,y,_,_=bounds(lines)
    if t=='OUT_SND1':
        parts=[((l,b,x,y),('OUT_SND1',))]
        for rect in paths:parts=tile(parts,rect,('JC_PAVERS',))
    elif t=='OUT_GRVL2':
        center=576 if b>=448 else -576 if y<=-448 else 0
        v=(0,-1,0,center+128)
        parts=[((l,b,x,y),('JC_STREET',(1,0,0,0),v))]
        for x0 in ([-2468,-1320] if center==0 else [-80]):
            parts=tile(parts,(x0,center-128,x0+160,center+128),('JC_WALKX',(1,0,0,-x0),v))
        if center:
            for sx in [-1,1]:
                sy=1 if center>0 else -1
                parts=tile(parts,(min(sx*896,sx*1152),center-128,max(sx*896,sx*1152),center+128),
                           ('JC_BEND',(sx,0,0,-896),(0,sy,0,-448)))
    else:
        c=-1024 if x<0 else 1024
        v=(1,0,0,128-c)
        parts=[((l,b,x,y),('JC_STREET',(0,1,0,0),v))]
        if c<0:parts=tile(parts,(-1152,-128,-896,128),('JC_JCT',(1,0,0,1152),(0,-1,0,128)))
        else:parts=tile(parts,(896,-80,1152,80),('JC_WALKX',(0,1,0,80),v))
    out=''
    assert sum((xx-ll)*(yy-bb) for (ll,bb,xx,yy),_ in parts)==(x-l)*(y-b)
    for rect,args in parts:
        a=adjusted(lines,rect)
        a[0]=face(a[0],*args)
        out+=brush(a)
    return out

def transform(m):
    lines=m.group(1).strip().splitlines()
    names=[line.rsplit(' ) ',1)[1].split()[0] for line in lines]
    t=names[0]
    if 'XMASSTAR' in names:return ''
    if t in ('OUT_GRVL1','OUT_GRVL2','OUT_SND1') and len(lines)==6 and 'TUNNELWALL' in names:
        return ground(lines,t)
    if t=='SNOWMAN':
        # Turn the existing breakable hull into a four-sided roller-night poster kiosk.
        l,b,x,y,_,_=bounds(lines)
        for i,a in enumerate([(-1,0,0,x),(1,0,0,-l),(0,1,0,-b),(0,-1,0,y)]):
            u=(*a[:3],a[-1]*128/52)
            lines[i+2]=face(lines[i+2],'JC_JAM',u,(0,0,-1,368),52/128,150/368)
        for i in (0,1):lines[i]=lines[i].replace('SNOWMAN','METAL')
        return brush(lines)
    if t=='C1A0_LABFLR':
        lines[0]=face(lines[0],t,(1,0,0,256),(0,-1,0,128),1.5,1.5)
    for i,n in enumerate(names):
        new={'OUT_SND2':'JC_ROOF','OUT_GRVL1':'JC_DRIVE','OUT_GRVL2':'JC_DRIVE','PINEXMAS':'PINE'}.get(n)
        if n=='OUT_SND2':
            for item in ('PLANK','CLAYTILE','AWNING','BRICK','ROOF_LOUVER'):
                if item in names:new='METAL' if item=='ROOF_LOUVER' else item
        if n=='OUT_SND1':
            new=next((k for k in names if k in ('CARRED','CARSILVER','CARBLUE')),None)
            if len(lines)>6 and new is None:new='JC_HEDGE'
        if new:lines[i]=lines[i].replace(' '+n+' ',' '+new+' ')
    return brush(lines)

def ent(cls,xyz,**kw):
    return '{\n'+''.join(f'"{k}" "{v}"\n' for k,v in dict(classname=cls,origin=xyz,**kw).items())+'}\n'
def rain_sound(xyz,i):
    return ent('ambient_generic',xyz,message=f'{name}/rain{i%3+1}.wav',health=6,spawnflags=4,pitch=100,pitchstart=100)
def points(m):
    s=m.group(0)
    e=dict(re.findall('"([^"]+)" "([^"]*)"',s))
    cl=e['classname'];target=e.get('targetname','')
    if target.startswith('snowman'):return ''
    if 'hillpine' in e.get('model',''):
        x=int(e['origin'].split()[0])
        # Keep the tallest skyline pines. Mix in broad canopies over the summer slopes.
        if x in (989,3081,-3455,333,-3958,-1723,965,123,2497,-3181,2960,-3677):
            variant=0 if x in (989,3081,333,-3958,965,2497,-3181) else 1
            s=re.sub(r'hillpine[0-2].mdl',f'oak{variant}.mdl',s)
        # Keep networked origins inside the legacy coordinate range.
        if x<-4095:
            nx=-4080
            s=s.replace(f'"origin" "{x} ',f'"origin" "{nx} ')
            s=s.replace('hillpine',f'west{abs(x)}_')
        return s
    if 'wind_loop' in e.get('message',''):
        x,y,z=map(int,e['origin'].split())
        i={(0,880):2,(0,-880):2,(-1700,0):1,(-2400,0):0,(-1000,900):0,
          (-1000,-900):1,(1000,900):1,(1000,-900):0,(1700,600):2,(1700,-600):2,(-1300,1300):1,(1300,1300):0}[(x,y)]
        return rain_sound(f'{x} {y} 195',i)
    if target=='pcs_flakes':
        return s.replace('"184"','"95"').replace('237 246 255','204 228 255')
    if target.startswith('pcs_snow'):
        alpha=[95,104,114,127,140,150][int(target[-1])]
        return re.sub(r'"renderamt" "\d+"',f'"renderamt" "{alpha}"',s)
    if target in ('pcs_storm_a','pcs_storm_b'):
        # Separate peaks for a nearer and a more distant roll. 15 targets per manager (max. 16).
        a=target.endswith('_a')
        flash=12.1 if a else 16.2
        s=s[:-2]+f'"summer_flash" "{flash}"\n"summer_flash#2" "{flash+0.24:.2f}"\n"thunder_{1 if a else 2}" "{13.35 if a else 19.1}"\n}}\n'
        return s.replace('"32"','"29"' if a else '"37"')
    if cl=='light':
        if e['_light'] in ['255 220 120 60','255 120 90 50']:return ''
        if target=='xlights':return s.replace(e['_light'],'255 181 99 65')
        return s.replace('140 155 185 800','170 193 210 845').replace('140 155 185 700','165 190 205 745').replace('255 205 140 260','255 202 137 172').replace('255 200 130 300','255 196 118 245')
    return s
def write_map():
    s=(base/(old+'.map')).read_text()
    s=re.sub(r'\{\n(\([^{}]+)\}\n',transform,s)
    s=re.sub(r'\{\n"classname" "func_breakable"\n"material" "4"\n"gibmodel" "models/justincon_2026/snowgib.mdl"\n"health" "60"\n"target" "snowman\d+"\n"rendermode" "2"\n"renderamt" "0"\n','{\n"classname" "func_breakable"\n"material" "1"\n"health" "60"\n',s)
    s=re.sub(r'\{\n"classname" "[^{}]*\}\n',points,s)
    for k,v in [(old,name),('JustinCon 2026','JustinCon - Summer Storm'),('pcs_flakes','jc_rain'),('pcs_snow','jc_gust'),('pcs_storm','jc_storm'),('jc_mains','jcr_mains')]:
        s=s.replace(k,v)
    for i,xyz in enumerate(['-1010 10 209','45 -5 212','1030 80 219','-2370 -890 200','-2380 919 180','-525 40 1001']):
        s+=rain_sound(xyz,[2,0,1,1,2,2][i])
    for i,xyz in enumerate(['-846 345 780','670 -430 776'],1):
        s+=ent('ambient_generic',xyz,targetname=f'thunder_{i}',message=f'{name}/thunder{i}.wav',health=5 if i==1 else 4,spawnflags=25,pitch=100,pitchstart=100)
    # Short, cool flashes are baked outdoors and follow occlusion. No HUD or full-screen flash.
    for xyz in ['-2190 0 729','-710 231 735','821 -162 749']:
        s+=ent('light',xyz,targetname='summer_flash',_light='182 212 255 935',spawnflags=1)
    s=s.replace(' JC_STREET ',' +0JC_STREET ').replace(' OUT_SND1 ',' OUT_GRSS1 ').replace('"globalstate" "jc_', '"globalstate" "jcr_')
    assert not any(k in s for k in ('snowman','snowgib','pcs_snow','SNOWMAN','PINEXMAS','XMASSTAR','OUT_GRVL','OUT_SND2',old))
    assert s.count('"jc_rain"')==62 and s.count('"summer_flash"')==5
    (root/(name+'.map')).write_bytes(s.replace('\n','\r\n').encode('ascii'))
def outdoor_mdl(path):
    data=bytearray(path.read_bytes())
    u=lambda i:struct.unpack_from('<i',data,i)[0]
    tex=u(184);palette=u(tex+76)+u(tex+68)*u(tex+72)
    def color(i,col):data[palette+3*i:palette+3*i+3]=bytes(map(round,col))
    if 'xlights' in path.name:
        for i,c in enumerate([(252,185,93),(255,205,136),(255,193,115),(255,221,156)]):
            color(i+2,[x*.4 for x in c]);color(i+6,c);color(i+10,[min(255,x*.6+123) for x in c])
        # All patio bulbs glow steadily and still respond to the neighbourhood fuse.
        for i in range(u(140)):
            struct.pack_into('<6f',data,u(144)+112*i+64,0,0,0,0,0,0)
            struct.pack_into('<6f',data,u(144)+112*i+88,0,0,0,0,0,0)
        for j in (88,112,u(168)+96):struct.pack_into('<f',data,j+8,-28)
    else:
        for i in range(32):color(i,(17+i*1.9,50+i*2.1,39+i*.95))
    path.write_bytes(data)
def assets():
    for src in (base/'valve').rglob('*'):
        if not src.is_file():continue
        rel=src.relative_to(base/'valve').as_posix().replace(old,name)
        if rel.startswith('maps/') or src.name.startswith(('snowman','snowgib','wind_loop')):continue
        if re.fullmatch(r'(air|c)\d\d.mdl',src.name) or rel.startswith('gfx/'): continue
        dest=valve/rel
        shutil.copyfile(src,dest)
        if dest.name.startswith(('hillpine','xlights')):outdoor_mdl(dest)
    # Store the western pines as offsets in their meshes. Their world locations stay identical.
    for x,variant in ((-4136,1),(-4223,0),(-4275,1)):
        key=f'west{abs(x)}_{variant}.mdl'
        data=bytearray((md/f'hillpine{variant}.mdl').read_bytes())
        u=lambda i:struct.unpack_from('<i',data,i)[0]
        dx=x+4080
        struct.pack_into('<64s',data,8,key.encode())
        def shift(i):
            struct.pack_into('<f',data,i,struct.unpack_from('<f',data,i)[0]+dx)
        for j in (88,112,u(168)+96):
            shift(j);shift(j+12)
        for i in range(u(204)):
            model=u(u(208)+76*i+72)
            for v in range(u(model+80)):shift(u(model+88)+12*v)
        (md/key).write_bytes(data)

if __name__ == '__main__':
    write_map()
    materials.write_wad(base/(old+'.wad'),root/(name+'.wad'))
    assets()
    oaks.generate(md)
    sky.generate(valve/'gfx'/'env'/name)
