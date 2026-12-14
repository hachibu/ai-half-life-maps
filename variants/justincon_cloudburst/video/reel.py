"""Render a 30-second Cloudburst walkthrough from the repository root."""
import itertools
import json
import math
import re
import struct
import subprocess
import tempfile
import wave
from pathlib import Path

import numpy as np

BASE = Path("build/justincon_wx")
VALVE = BASE / "valve"
FPS = 30
# Duration, storm clock, plane clock, horizontal FOV, three eye and three target keys.
SHOTS = [
    (7,57,4,82, (-2780,-40,59),(-2490,5,65),(-2160,36,79),(-2010,172,84),(-1860,280,107),(-1730,242,85)),
    (5,73,44.5,79, (-832,490,52),(-550,502,48),(-157,514,45),(12,680,80),(302,682,91),(591,620,70)),
    (8.5,87,11,78, (811,526,124),(578,496,60),(383,531,59),(84,951,82),(358,861,91),(398,895,86)),
    (4.5,105,16,82, (-1350,495,424),(-1020,325,365),(-645,230,221),(-55,-120,145),(220,-105,160),(397,-80,149)),
    (5,121,48,83, (317,-121,74),(681,-337,238),(908,-581,375),(-567,37,85),(-237,73,90),(-118,68,90)),
]


def cameras():
    theta = np.linspace(-math.pi/2, 1.5*math.pi, 25)
    points = np.rint([800*np.cos(theta), 480*np.sin(theta)])
    points[1, :3] = points[1, -3:] = -480
    points[1, 10:15] = 480
    lengths = np.r_[0, np.cumsum(np.linalg.norm(np.diff(points), axis=0))]

    def at(d):
        return np.array([np.interp(d % lengths[-1], lengths, v) for v in points])

    frames = []
    for duration, start, plane, fov, *keys in SHOTS:
        n = round(duration*FPS)
        for i in range(n):
            u = i/(n-1)
            u = .73*u + .27*u*u*(3-2*u)
            weights = [(1-u)**2, 2*u*(1-u), u*u]
            eye, target = np.array(keys).reshape(2,3,3).transpose(0,2,1) @ weights
            d = 140*(plane+i/FPS)
            pos = at(d)
            dx, dy = at(d+80)-pos
            frames.append(dict(Eye=eye.tolist(), Target=target.tolist(), Time=start+i/FPS,
                               FOV=fov, Plane=[*pos,872], Yaw=math.atan2(dy,dx)+math.pi))
    return frames


def snapshot(bsp, entities, state, dest):
    """Append a temporary entity lump for the shot, retaining the compiled lightmaps."""
    def replace(m):
        ent = m.group()
        target = re.search(rb'"targetname" "([^"]+)"', ent)
        if target and target[1] in state:
            name = target[1]
            level = state[name]
            if name != b'wx_ripple':
                flag = int(bool(level) != (name == b'summer_flash'))
                ent = re.sub(rb'"spawnflags" "[0-9]+"', b'"spawnflags" "%d"' % flag, ent)
            ent = re.sub(rb'"renderamt" "[0-9]+"', b'"renderamt" "%d"' % level, ent)
        return ent

    edited = re.sub(rb'\{[^{}]+\}', replace, entities)
    struct.pack_into('<II', bsp, 4, len(bsp), len(edited))
    dest.write_bytes(bsp + edited)


def weather(frame):
    t = frame['Time']
    def current(events):
        return max((when, level) for when,level in events if t >= when)[1]

    # First storm in weather.py. Only the visible intervals are included in the reel.
    return {
        b'wx_rain': current([(0,0),(60,36),(62,52),(65,68),(68,86),(71,104),(75,114),
                             (108,104),(111,86),(114,68),(118,52),(122,36),(124,0)]),
        b'wx_ripple': current([(0,0),(62,32),(65,63),(68,95),(71,132),(75,166),
                               (108,132),(111,95),(114,63),(118,32),(122,0)]),
        b'wx_gust': current([(0,0),(75,24),(77,48),(79,78),(81.5,113),(84,147),
                             (102,113),(104.5,78),(107,48),(109.5,24),(111,0)]),
        b'summer_flash': 90 <= t < 90.2,
    }


def soundtrack(dest):
    sr = 22050
    t = np.arange(30*sr)/sr

    def loop(name):
        with wave.open(str(VALVE / 'sound' / 'justincon_wx' / (name+'.wav'))) as f:
            assert (f.getframerate(),f.getnchannels(),f.getsampwidth()) == (sr,1,2)
            x = np.frombuffer(f.readframes(f.getnframes()), '<i2')/32768.
        return np.resize(x,t.size)

    def fade(start, end):
        u = np.clip((t-start)/(end-start),0,1)
        return u*u*(3-2*u)

    rain = .58*(loop('rain1')+loop('rain2')+loop('rain3'))
    mix = .70*loop('breeze') + rain*(fade(3,9)-fade(23,28))
    mix += .40*loop('gust')*(fade(10,13)-fade(21,25))
    # First flash at 15 s into the cut. Near thunder 1.25 seconds later.
    offset = round(16.25*sr)
    size = round(6.2*sr)
    mix[offset:offset+size] += .52*loop('thunder1')[:size]
    mix = .97*np.tanh(mix*1.2)*fade(0,.25)*(1-fade(29.1,30))
    with wave.open(str(dest),'wb') as f:
        f.setparams((1,2,sr,0,'NONE','NONE'))
        f.writeframes(np.rint(mix*32767).astype('<i2').tobytes())


def render(tmp):
    bsp = bytearray((VALVE / 'maps/justincon_wx.bsp').read_bytes())
    start,size = struct.unpack_from('<II',bsp,4)
    entities = bsp[start:start+size]
    exe, scene, audio = tmp/'video', tmp/'scene.bsp', tmp/'sound.wav'
    out = tmp/'demo.mp4'
    print('Compiling the preview renderer',flush=True)
    subprocess.run(['go','build','-o',exe,Path(__file__).with_name('main.go')],check=True,timeout=180)
    soundtrack(audio)
    cmd = ['ffmpeg','-v','error','-f','rawvideo','-s','960x540','-pixel_format','rgb24',
           '-r',str(FPS),'-i','pipe:0','-i',audio,'-vf','fade=out:st=29.45:d=0.55',
           '-c:v','libx264','-pix_fmt','yuv420p','-crf','21','-maxrate','2050k',
           '-bufsize','2500k','-c:a','aac','-b:a','112k','-movflags','+faststart',out]
    with subprocess.Popen(cmd, stdin=subprocess.PIPE) as encode:
        total = 0
        for state, segment in itertools.groupby(cameras(),weather):
            snapshot(bsp,entities,state,scene)
            frames = list(segment)
            total += len(frames)
            print(f'Rendering through frame {total}/900',flush=True)
            subprocess.run([exe,scene,VALVE],input=json.dumps(frames).encode(),
                           stdout=encode.stdin,check=True,timeout=180)
        encode.stdin.close()
        if encode.wait(timeout=90) or total != 900 or out.stat().st_size > 9500000:
            raise RuntimeError('Video encoding or size check failed')
    out.replace(BASE / 'justincon_wx_demo.mp4')


if __name__ == '__main__':
    with tempfile.TemporaryDirectory(dir=BASE) as work:
        render(Path(work))
