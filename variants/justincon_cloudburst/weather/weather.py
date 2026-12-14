"""Turn the summer scenery into the playable Cloudburst map."""
from pathlib import Path
from collections import Counter
import argparse, shutil, re
import streets

OLD='justincon_rain'
MAP='justincon_wx'
# dry time, rainfall time, flash time from first drop, thunder recording
SHOWERS=[(60,64,30,1),(56,56,28,2),(64,64,33,1),(60,56,26,2)]
assert sum(t[0] for t in SHOWERS)==sum(t[1] for t in SHOWERS)==240
RAIN=[36,52,68,86,104,114]
RINGS=[0,32,63,95,132,166]
GUST=[24,48,78,113,147]

def point(cl,origin='0 0 530',**kv):
    return '{\n'+''.join(f'"{k}" "{v}"\n' for k,v in dict(classname=cl,origin=origin,**kv).items())+'}\n'
def timer(name,*events):
    assert 0<len(events)<=16
    c=Counter();d={}
    for sec,target in events:
        c[target]+=1
        key=target+('#'+str(c[target]) if c[target]>1 else '')
        d[key]=sec
    return point('multi_manager',targetname=name,**d)
def controller():
    s=point('trigger_auto',target='wx_a',triggerstate=1,spawnflags=1)
    for i,(dry,wet,bolt,kind) in enumerate(SHOWERS):
        # The separate peak sequence has one flash, with a single matching sound delayed by distance.
        assert 24<bolt<wet-22
        s+=timer('wx_'+'abcd'[i],(dry,'wx_rise'),(dry+bolt,'summer_flash'),
            (round(dry+bolt+.2,2),'summer_flash'),(round(dry+bolt+(1.25 if kind==1 else 2.9),2),f'thunder_{kind}'),
            (dry+wet-22,'wx_tail'),(dry+wet,'wx_'+'bcda'[i]))
    # Relay the whole sprite sets once at either end. Hide completely while dry.
    s+=timer('wx_rise',(0,'wx_rain'),(0,'wx_sound'),(2,'wx_p1'),(5,'wx_p2'),(8,'wx_p3'),
             (11,'wx_p4'),(15,'wx_p5'),(15,'wx_gust'),(16,'wx_wind'),(17,'wx_g1'),
             (19,'wx_g2'),(21.5,'wx_g3'),(24,'wx_g4'))
    s+=timer('wx_tail',(0,'wx_g3'),(2.5,'wx_g2'),(3.5,'wx_wind'),(5,'wx_g1'),
             (6,'wx_p4'),(7.5,'wx_g0'),(9,'wx_gust'),(9,'wx_p3'),(12,'wx_p2'),
             (14.7,'wx_sound'),(16,'wx_p1'),(20,'wx_p0'),(22,'wx_rain'))
    for prefix,group,levels in [('p','rain',RAIN),('p','ripple',RINGS),('g','gust',GUST)]:
        for i,alpha in enumerate(levels):
            s+=point('env_render',targetname=f'wx_{prefix}{i}',target=f'wx_{group}',renderamt=alpha,spawnflags=13)
    # Quiet wind stays under the storm. Keep all emitters outside so that
    # the distance to the LAN hall attenuates them. Wind swells through the peak.
    for origin in ['-2210 30 178','-680 465 215','617 -422 210','1460 870 180','-1470 -950 195','-320 10 1005']:
        s+=point('ambient_generic',origin,message=MAP+'/breeze.wav',health=3,spawnflags=4,pitch=100,pitchstart=100)
        s+=point('ambient_generic',origin,targetname='wx_wind',message=MAP+'/gust.wav',
                 health=3,spawnflags=20,pitch=100,pitchstart=100,volstart=1,fadein=97,fadeout=97)
    return s

def change(m):
    data=m.group()
    kv=dict(re.findall(r'"([^"]+)" "([^"]*)"',data))
    target=kv.get('targetname','')
    cl=kv['classname']
    if target=='jc_rain':
        assert cl=='env_sprite'
        kv.update(spawnflags=0,targetname='wx_rain',renderamt=RAIN[0])
        result=emit(kv)
        if '/c' in kv['model']:
            kv.update(model=kv['model'].replace('/c','/g'),targetname='wx_gust',renderamt=GUST[0])
            result+=emit(kv)
        return result
    if target.startswith(('jc_gust','jc_storm')) or kv.get('target')=='jc_storm_a':return ''
    if cl=='ambient_generic':
        if re.search(r'/rain[123]\.wav$',kv.get('message','')):
            kv.update(targetname='wx_sound',spawnflags=20,health=6,volstart=1,fadein=98,fadeout=95)
            return emit(kv)
        if target in ('thunder_1','thunder_2'):
            kv['spawnflags']=49 # Play everywhere + start silent + do NOT loop
            return emit(kv)
    return data
def emit(kv):
    return '{\n'+''.join(f'"{k}" "{v}"\n' for k,v in kv.items())+'}\n'

def convert(src,out):
    out.mkdir(exist_ok=True,parents=True)
    valve=out/'valve'
    for f in (src/'valve').rglob('*'):
        if not f.is_file() or f.name.startswith('.') or 'maps' in f.relative_to(src/'valve').parts:continue
        if re.fullmatch(r'(air|c)\d\d\.mdl',f.name):continue
        path=valve/str(f.relative_to(src/'valve')).replace(OLD,MAP)
        path.parent.mkdir(exist_ok=True,parents=True)
        shutil.copyfile(f,path)
    import rain, sound
    rain.generate(valve/'models'/MAP)
    sound.generate(valve/'sound'/MAP)
    root=src
    srcmap=(root/f'{OLD}.map').read_text()
    rings=streets.overlays(srcmap)
    converted=re.sub(r'\{\n"classname" "[^{}]*\}\n',change,srcmap)
    converted=converted.replace(OLD,MAP).replace('JustinCon - Summer Storm','JustinCon - Cloudburst')
    converted=converted.replace(' +0JC_STREET ',' JC_WETROAD ').replace('jcr_mains','jcwx_mains')
    converted+=rings+controller()
    for name,num in [('rain',56),('gust',32),('wind',6),('ripple',5),('sound',18)]:
        assert converted.count(f'"targetname" "wx_{name}"')==num,name
    assert 'jc_storm' not in converted and 'jc_gust' not in converted
    (out/f'{MAP}.map').write_text(converted,newline='\r\n')
    streets.wad(root/f'{OLD}.wad',out/f'{MAP}.wad')
    (valve/'maps').mkdir(exist_ok=True)
    refs=sorted(f.relative_to(valve).as_posix() for f in valve.rglob('*') if f.is_file() and 'maps' not in f.relative_to(valve).parts and not f.name.startswith('.'))
    assert len(refs)==184,len(refs)
    (valve/'maps'/f'{MAP}.res').write_text('// JustinCon - Cloudburst\n'+'\n'.join(refs)+'\n')
    print('Generated map with',len(refs),'assets. Entities:',converted.count('"classname"'))
if __name__=='__main__':
    parser=argparse.ArgumentParser()
    parser.add_argument("summer_storm",type=Path)
    parser.add_argument("out",type=Path)
    a=parser.parse_args()
    assert a.summer_storm.resolve()!=a.out.resolve()
    convert(a.summer_storm,a.out)
