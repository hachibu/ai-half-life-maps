"""Synthesize the summer storm soundscape using only NumPy and the standard library."""
from pathlib import Path
from struct import pack

import numpy as np

SR = 22050
TAU = 2 * np.pi


def _save(path, wave, looping=False):
    """Mono PCM. Half-Life uses the offset of the first cue for a loop start."""
    assert np.isfinite(wave).all() and np.max(np.abs(wave)) < 1
    pcm = np.rint(wave * 32767).astype('<i2').tobytes()
    fmt = pack('<4sIHHIIHH', b'fmt ', 16, 1, 1, SR, SR * 2, 2, 16)
    cue = pack('<4sI3I4s3I', b'cue ', 28, 1, 1, 0, b'data', 0, 0, 0) if looping else b''
    body = b'WAVE' + fmt + cue + pack('<4sI', b'data', len(pcm)) + pcm
    path.write_bytes(b'RIFF' + pack('<I', len(body)) + body)


def _band(n, lo, hi, rng, slope=0., order=3):
    """Random Fourier series. The carrier and all the wind modulators wrap exactly."""
    f = np.fft.rfftfreq(n, 1 / SR)
    f[0] = 1.
    shape = f ** slope / np.sqrt((1 + (lo / f)**(2 * order)) * (1 + (f / hi)**(2 * order)))
    shape[0] = 0.
    spectrum = (rng.standard_normal(len(f)) + 1j * rng.standard_normal(len(f))) * shape
    x = np.fft.irfft(spectrum, n=n)
    return x / x.std()


def _reflection(x, delay, level, loop=True):
    shifted = np.roll(x, int(delay * SR))
    if not loop:
        shifted[:int(delay * SR)] = 0
    return shifted * level


def _droplets(n, surface, rng):
    """Scatter independent transient taps, each with a little splash and a wet resonant body."""
    layer = np.zeros(n)
    # First sound lives on dark asphalt, second among the trees, third by the drains.
    for group, rates in enumerate(((277, 344, 145), (59, 44, 60), (7, 3.5, 5))):
        hits = rng.poisson(n / SR * rates[surface])
        for start in rng.integers(n, size=hits):
            tau = rng.uniform(.0018, .0042) * (1., 1.65, 2.6)[group]
            level = rng.uniform(.45, 1.)**1.8 * (1., 1.42, 1.92)[group]
            f = ((2800, 1850, 3240), (1350, 932, 1760), (958, 590, 840))[group][surface]
            f *= rng.uniform(.69, 1.38)
            m = int(6.5 * tau * SR)
            t = np.arange(m) / SR
            # Air cavities pinch off after impact and shrink, bending the pitch upwards.
            ring = np.sin(TAU * f * (t + .08 * (t - tau * (1 - np.exp(-t / tau)))))
            tap = rng.standard_normal(m)
            tap = (tap + np.roll(tap, 1) * (.63, .8, .31)[surface]) * .58
            attack = 1 - np.exp(-t / .00018)
            hit = level * attack * (tap * np.exp(-t / tau) +
                (.30, .19, .39)[surface] * ring * np.exp(-t / (1.3 * tau)))
            edge = min(m, n - start)
            layer[start:start + edge] += hit[:edge]
            layer[:m - edge] += hit[edge:]
    # Keep the taps distinct from the wind. Keep the very top of the spectrum soft.
    f = np.fft.rfftfreq(n, 1 / SR)
    layer = np.fft.irfft(np.fft.rfft(layer) * (1 - np.exp(-(f / 370)**2)) /
                         np.sqrt(1 + (f / 7050)**8), n=n)
    return layer / layer.std()


def _rain(surface):
    rng = np.random.default_rng(116240 + surface)
    n = (7 * SR, 17 * SR // 2, 31 * SR // 4)[surface]
    band = lambda lo, hi, slope=0.: _band(n, lo, hi, rng, slope)
    # Slightly different gust lengths keep neighbouring sources from pulsing together.
    gust = np.tanh(.65 * band(.12, .48) + .26 * band(.53, 1.7))
    swell = 1 + .17 * gust
    wind = .48 * band(62, 318, -.3) + .29 * band(300, 940, -.65)
    bed = .68 * band(430, 3300, -.46) + (.41, .31, .39)[surface] * band(2650, 7200, -.56)
    bed *= (1 + .069 * band(2.6, 14) + .053 * band(20, 73))
    drops = _droplets(n, surface, rng)
    taps = drops + _reflection(drops, .0201, .13) + _reflection(drops, .0527, .08)
    rain = wind * swell**2 + bed * swell + (.58, .52, .67)[surface] * taps * (1 + .14 * gust)
    rain -= rain.mean()
    return .80 * np.tanh(.097 * rain / rain.std())


def _pulse(t, at, attack, decay):
    age = np.maximum(t - at, 0.)
    return (1 - np.exp(-age / attack)) * np.exp(-age / decay)


def _thunder(distant):
    rng = np.random.default_rng(8311 + distant)
    n = int((7.8 if distant else 6.2) * SR)
    t = np.arange(n) / SR
    band = lambda lo, hi, slope=0.: _band(n, lo, hi, rng, slope)
    # Branches on the near end of the channel arrive in sharp clusters.
    onset = [(0., .60), (.031, 1.), (.105, .73), (.162, .44), (.38, .29)] if not distant else [
        (0., .32), (.080, .48), (.26, .57), (.6, .44), (.69, .28)]
    crack = np.zeros(n)
    chest = np.zeros(n)
    for at, scale in onset:
        crack += scale * _pulse(t, at, .009 if distant else .0018, .087 if distant else .056)
        chest += scale * _pulse(t, at + .012, .017 if distant else .005, .27 if distant else .17)
    clap = (.66 * band(370, 2500 if distant else 5400, -.65) +
            .72 * band(160, 800, -.6)) * crack
    clap *= .33 if distant else .92
    clap += chest * (.72 * band(74, 220, -.5) + .34 * band(180, 504, -.66))
    # Lower, later echoes from the hills and the far end of the strike.
    clusters = [(0.03, 1.1), (.27, .67), (1.0, .52), (1.53, .35), (2.4, .23), (3.36, .10)]
    if distant:
        clusters = [(.05, .73), (.53, .59), (.96, .96), (1.78, .61), (2.26, .43),
                    (2.94, .52), (3.7, .25), (4.62, .10)]
    roll = np.zeros(n)
    swell = np.zeros(n)
    for at, gain in clusters:
        spread = min(.22, .025 + at * .054)
        roll += gain * _pulse(t, at, spread, .73 + .2 * at)
        for _ in range(7):
            swell += gain * rng.uniform(.1, .44) * _pulse(
                t, at + rng.uniform(0, .43), spread * .3, rng.uniform(.08, .28))
    rumble = roll * (.74 * band(29, 87, -.35) + .30 * band(70, 139))
    rumble += swell * (.57 * band(52, 195, -.5) + .17 * band(175, 393))
    direct = clap + rumble * (1.16 if distant else .90)
    sound = direct.copy()
    for delay in rng.uniform(.061, .72, 24):
        sound += _reflection(direct, delay, .121 * np.exp(-delay / .43), loop=False)
    tail = np.clip((t[-1] - t) / 1.4, 0., 1.)
    sound *= tail * tail * (3 - 2 * tail)
    # Soft peaks let the body carry on smaller speakers. Leave the distant take quieter.
    return (.62 if distant else .90) * np.tanh(sound * (.54 if distant else .69))


def _chirps(n, rng):
    """Short trills from two distant tree crickets with their own pulse rhythms."""
    calls = np.zeros(n)
    for home, pitch, gap, gain in ((1.4, 3360., .029, .67), (6.7, 4210., .021, .43)):
        while home < n / SR:
            count = int(rng.integers(2, 5))
            for group in range(count):
                onset = home + group * rng.uniform(.32, .38)
                rate = gap * rng.uniform(.96, 1.04)
                level = gain * rng.uniform(.42, 1.)
                for k in range(int(rng.integers(3, 7))):
                    f = pitch * rng.uniform(.994, 1.006)
                    length = int(rate * rng.uniform(.50, .76) * SR)
                    start = int((onset + k * rate) * SR)
                    t = np.arange(length) / SR
                    tone = np.sin(TAU * f * (t - .009 * t*t/t[-1]) + rng.uniform(0, TAU))
                    calls[(start + np.arange(length)) % n] += level * tone * np.hanning(length)
            home += rng.uniform(5.5, 9.5)
    return calls + _reflection(calls, .034, .20) + _reflection(calls, .088, .08)


def _wind(strong):
    """Outdoor breeze under the lulls, or a gust front with fuller treetop and roof noise."""
    rng = np.random.default_rng(195201 + strong)
    seconds = 16 if strong else 22
    n = seconds * SR
    t = np.arange(n) / SR

    def band(lo, hi, slope=0., order=3):
        return _band(n, lo, hi, rng, slope, order)

    # A few wind fronts superimposed on slower movement. The pulses have
    # raised cosine edges and may cross the seam of the looping file.
    front = np.zeros(n)
    for at, width, height in ([(3.3, 2.7, .95), (5.3, 1.8, .51),
                               (9.4, 1.4, .48), (12.2, 2.6, .82)] if strong else
                              [(5.9, 3.1, .55), (10.5, 2.3, .29), (16.9, 3.8, .63)]):
        dt = (t - at + seconds / 2) % seconds - seconds / 2
        front += height * np.cos(np.clip(dt / width, -1., 1.) * np.pi/2)**2
    speed = np.clip(.30 + .61 * front + .09 * np.tanh(band(.2, .85))
                    + .048 * np.tanh(band(.8, 2.8)), .08, 1.)
    # Richer low mids in strong wind. A narrow band shifts up across
    # the roof edge as the front passes, giving the gust a soft howl.
    pressure = (.57 * band(56, 201, -.32) + .43 * band(145, 534, -.40))
    air = (.70 * band(330, 1160, -.35) + .15 * band(1060, 3000, -.45))
    if strong:
        x = pressure * (.37 + 1.27 * speed) + air * (.18 + .71 * speed)
        shift = np.roll(speed, round(.24 * SR))
        roof = np.zeros(n)
        for i, centre in enumerate((215, 263, 320, 389, 472)):
            channel = band(centre * .942, centre * 1.058, order=15)
            roof += channel * np.exp(-.5 * ((shift * 4 - i) / .79)**2)
        x += .69 * roof * shift**1.65
        x += .69 * band(67, 154, -.25) * speed**1.6
    else:
        # Wind at ground level subsides, bringing out distant leaves and insects.
        x = pressure * (.21 + .42 * speed) + air * (.20 + .55 * speed)

    # The nearby canopy rustles in waves a little after the wind arrives.
    # Higher bands flutter faster than the larger branches.
    for delay, strength in ((.12, .80), (.52, .52)):
        leaf_wind = np.roll(speed, round(delay * SR))
        branch = band(610, 2070, -.46)
        leaves = .61 * band(1550, 3980, -.45) + .25 * band(3600, 6700, -.40)
        flutter = 1 + .29 * np.tanh(band(4, 15)) + .19 * np.tanh(band(21, 58))
        envelope = (.15 + leaf_wind**1.5) * (1 + .42 * np.tanh(band(.84, 3.8)))
        x += strength * envelope * flutter * (.52 * branch + (.78 if strong else 1.) * leaves)
    if not strong:
        x += .48 * _chirps(n, rng)
    x -= x.mean()
    # Soft limiting keeps gust peaks below thunder. Trim the low end for
    # headroom and the top octave to suppress roughness at game sample rates.
    y = .86 * np.tanh((.119 if strong else .0585) * x / x.std())
    f = np.fft.rfftfreq(n, 1/SR)
    response = (1 - np.exp(-(f/39)**4)) / np.sqrt(1 + (f/7280)**14)
    y = np.fft.irfft(np.fft.rfft(y) * response, n=n)
    # Start near a calm zero crossing for clean starts even without fades.
    edge = np.abs(y) + np.abs(np.roll(y, 1))
    return np.roll(y, -int(np.argmin(edge[:SR])))


def generate(outdir: Path, *, wind_only=False):
    outdir = Path(outdir)
    outdir.mkdir(parents=True, exist_ok=True)
    if not wind_only:
        for i in range(3):
            _save(outdir / f'rain{i + 1}.wav', _rain(i), True)
        for i in range(2):
            _save(outdir / f'thunder{i + 1}.wav', _thunder(bool(i)))
    for name, strong in (('breeze', False), ('gust', True)):
        _save(outdir / f'{name}.wav', _wind(strong), True)


if __name__ == '__main__':
    import argparse
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('outdir', type=Path, help='Map-specific folder under valve/sound')
    parser.add_argument('--all', action='store_true', help='Also rebuild rain and thunder')
    args = parser.parse_args()
    generate(args.outdir, wind_only=not args.all)
