"""Procedural, tileable textures for lum's reading-cabinet theme.

Every texture is a gray image centered on mid gray, meant to be laid over a
flat color with `background-blend-mode: overlay`, so one image serves light
and dark palettes alike. Periodic noise comes from shaping a random spectrum,
which makes every tile seamless by construction.
"""

import sys

import numpy as np
from PIL import Image

rng = np.random.default_rng(1871)


def periodic_noise(h, w, wave_y, wave_x, slope=2.0, smooth=False):
    """Noise whose features are about wave_y × wave_x pixels; smooth drops the fine detail."""
    fy = np.fft.fftfreq(h)[:, None]
    fx = np.fft.rfftfreq(w)[None, :]
    radius = np.sqrt((fy * wave_y) ** 2 + (fx * wave_x) ** 2)
    amplitude = np.exp(-(radius**2)) if smooth else 1.0 / (1.0 + radius**slope)
    amplitude[0, 0] = 0
    spectrum = amplitude * (rng.normal(size=amplitude.shape) + 1j * rng.normal(size=amplitude.shape))
    field = np.fft.irfft2(spectrum, s=(h, w))
    return field / field.std()


def smoothstep(a, b, x):
    t = np.clip((x - a) / (b - a), 0, 1)
    return t * t * (3 - 2 * t)


def stamp_pores(field, count, length, width, mask=None, depth=0.5):
    """Darkens short dashes along x, the cut vessels of the wood."""
    h, w = field.shape
    ys = rng.integers(0, h, count)
    xs = rng.integers(0, w, count)
    half = int(length * 1.5)
    offsets_x = np.arange(-half, half + 1)
    offsets_y = np.arange(-2, 3)
    kernel = np.exp(-(offsets_x[None, :] / length) ** 2 - (offsets_y[:, None] / width) ** 2)
    for y, x in zip(ys, xs):
        if mask is not None and rng.random() > mask[y, x]:
            continue
        rows = (y + offsets_y) % h
        cols = (x + offsets_x) % w
        strength = depth * rng.uniform(0.5, 1.0)
        field[np.ix_(rows, cols)] -= strength * kernel


def board(length, width, rings, seed_tone, porous, flecks=0, streaks=0.0):
    """One board, grain along x, quarter-sawn: long, nearly parallel rings."""
    bend = periodic_noise(width, length, width * 1.2, length * 0.5, smooth=True)
    ripple = periodic_noise(width, length, width * 0.3, length * 0.12, smooth=True)
    y = np.arange(width)[:, None] / width
    ring = rings * y + 0.9 * bend + 0.12 * ripple
    phase = ring - np.floor(ring)
    latewood = smoothstep(0.55, 0.82, phase) * (1 - smoothstep(0.9, 1.0, phase))
    fibers = periodic_noise(width, length, 1.2, 60, slope=2.0)
    fine = periodic_noise(width, length, 0.8, 9, slope=2.0)
    mottle = periodic_noise(width, length, width * 0.6, length * 0.3, smooth=True)
    tone = (
        -0.04 * latewood
        + 0.012 * fibers
        + 0.008 * fine
        + 0.02 * mottle
        + seed_tone
    )
    earlywood = 1 - smoothstep(0.15, 0.45, phase)
    pores = np.zeros_like(tone)
    stamp_pores(pores, int(length * width / porous), 3.5, 0.6, mask=0.25 + 0.75 * earlywood)
    tone += 0.09 * pores
    if streaks:
        bands = periodic_noise(width, length, width * 0.12, length * 0.8, smooth=True)
        tone += streaks * np.tanh(bands)
    if flecks:
        tone += 0.035 * ray_flecks(width, length, flecks)
    return tone


def ray_flecks(width, length, count):
    """The medullary rays a quarter-sawn oak shows: small lens-shaped flakes across the grain."""
    field = np.zeros((width, length))
    for _ in range(count):
        y, x = rng.integers(0, width), rng.integers(0, length)
        across = rng.uniform(4, 14)
        along = rng.uniform(1.0, 2.5)
        tilt = rng.uniform(-0.35, 0.35)
        half = int(across * 1.6)
        oy = np.arange(-half, half + 1)[:, None]
        ox = np.arange(-int(along * 3) - 4, int(along * 3) + 5)[None, :]
        u = oy
        v = ox - tilt * oy
        flake = np.exp(-(u / across) ** 2 - (v / along) ** 2)
        field[np.ix_((y + oy[:, 0]) % width, (x + ox[0]) % length)] += rng.uniform(0.6, 1.0) * flake
    return np.minimum(field, 1.0)


def panel(length, widths, rings, tones, porous, **species):
    """Boards side by side, each its own tone, with the joint between them."""
    boards = []
    for width, ring, tone in zip(widths, rings, tones):
        b = board(length, width, ring, tone, porous, **species)
        b[0, :] -= 0.11
        b[1, :] -= 0.03
        b[-1, :] += 0.015
        boards.append(b)
    return np.concatenate(boards, axis=0)


def leather(size):
    """Goat (morocco) grain: pebbles parted by fine creases, lit from above."""
    a = periodic_noise(size, size, 9, 9, slope=3)
    b = periodic_noise(size, size, 2.5, 2.5, slope=2.5)
    creases = np.exp(-(a**2) * 10.0)
    height = -1.0 * creases + 0.25 * b
    gy = np.roll(height, -1, 0) - np.roll(height, 1, 0)
    light = -gy
    mottle = periodic_noise(size, size, size * 0.3, size * 0.3, slope=3.0)
    return 0.045 * light / light.std() - 0.03 * creases + 0.025 * mottle


def paper(size):
    """Laid paper: faint chain lines and fibers, just enough to read as paper."""
    x = np.arange(size)[None, :]
    chain = np.exp(-(((x % (size // 8)) - size // 16) / 1.2) ** 2)
    laid = 0.5 + 0.5 * np.sin(np.arange(size)[:, None] * 2 * np.pi / 4)
    fibers = periodic_noise(size, size, 1.0, 1.0, slope=1.5)
    cloud = periodic_noise(size, size, size * 0.25, size * 0.25, slope=3.0)
    return -0.012 * chain - 0.006 * laid + 0.008 * fibers + 0.007 * cloud


def save(tone, path, quality):
    image = np.clip(0.5 + tone, 0, 1)
    Image.fromarray((image * 255 + 0.5).astype(np.uint8), mode="L").convert("RGB").save(
        path, "WEBP", quality=quality, method=6
    )


def main(out):
    oak = panel(1200, [300, 210, 270], [22, 15, 19], [0.0, -0.025, 0.018], porous=60, flecks=260)
    save(oak.T, f"{out}/oak.webp", 72)
    walnut = panel(1200, [300, 210, 270], [14, 10, 12], [0.0, -0.03, 0.02], porous=110, streaks=0.035)
    save(walnut.T, f"{out}/walnut.webp", 72)
    shelf = panel(1400, [40, 40], [5, 4], [0.01, -0.015], porous=70)
    save(shelf, f"{out}/shelf.webp", 75)
    save(leather(320), f"{out}/leather.webp", 70)
    save(paper(256), f"{out}/paper.webp", 70)


if __name__ == "__main__":
    main(sys.argv[1])
