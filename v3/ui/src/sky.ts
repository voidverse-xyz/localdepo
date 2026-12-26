// Cache the distant sky separately from the fast-moving foreground. The
// low-resolution gas layer stays soft while the star dust is drawn at 1:1.
export function distantSky(width: number, height: number) {
  const dust = document.createElement('canvas');
  dust.width = Math.ceil(width * 1.12);
  dust.height = Math.ceil(height * 1.12);
  const ctx = dust.getContext('2d')!;
  const count = Math.min(7500, Math.ceil(width * height / 390));
  for (let i = 0; i < count; i++) {
    const size = 0.4 + Math.random() ** 4 * 1.1;
    ctx.globalAlpha = 0.16 + Math.random() ** 2 * 0.69;
    ctx.fillStyle = i % 6 ? '#cbddff' : '#ffe1cb';
    ctx.fillRect(Math.random() * dust.width, Math.random() * dust.height, size, size);
  }
  return { dust, clouds: nebula(width, height) };
}

function nebula(width: number, height: number) {
  const plane = document.createElement('canvas');
  const scale = Math.min(1, 560 / Math.max(width, height));
  plane.width = Math.ceil(width * scale);
  plane.height = Math.ceil(height * scale);
  const ctx = plane.getContext('2d')!;
  const pixels = ctx.createImageData(plane.width, plane.height);
  const noise = noiseField();
  for (let y = 0; y < plane.height; y++) {
    const v = y / plane.height;
    for (let x = 0; x < plane.width; x++) {
      const u = x / plane.width;
      const nx = u * 3.5;
      const ny = v * 3.5;
      const distortion = noise(nx, ny);
      const ridge = v + 0.58 * u - 0.82 + 0.3 * (distortion - 0.5);
      let haze = 0;
      let amplitude = 0.48;
      let frequency = 1.6;
      for (let octave = 0; octave < 7; octave++) {
        haze += amplitude * noise((nx + distortion * 0.5) * frequency, ny * frequency + octave * 17);
        amplitude *= 0.55;
        frequency *= 2.12;
      }
      const band = Math.exp(-ridge * ridge * 9);
      const wisp = Math.exp(-Math.abs(ridge + (haze - 0.5) * 0.8) * 12);
      const light = Math.max(0, haze - 0.32) * (band + 0.82 * wisp);
      const purple = noise(nx + 17, ny - 5);
      const index = (y * plane.width + x) * 4;
      pixels.data[index] = 15 + 124 * purple + 65 * light;
      pixels.data[index + 1] = 163 - 100 * purple + 45 * light;
      pixels.data[index + 2] = 202 + 50 * purple;
      pixels.data[index + 3] = Math.min(182, 15 * band + 252 * light);
    }
  }
  ctx.putImageData(pixels, 0, 0);
  return plane;
}

// Stable noise keeps the nebula in place when resizing or reopening the preview.
function noiseField() {
  const field = new Float32Array(256 * 256);
  let seed = 813;
  for (let i = 0; i < field.length; i++) {
    seed = (Math.imul(seed, 1664525) + 1013904223) >>> 0;
    field[i] = seed / 4294967296;
  }
  const at = (x: number, y: number) => field[((y & 255) << 8) + (x & 255)];
  const smooth = (t: number) => t * t * (3 - 2 * t);
  return (x: number, y: number) => {
    const left = Math.floor(x);
    const top = Math.floor(y);
    const dx = smooth(x - left);
    const dy = smooth(y - top);
    const a = at(left, top) * (1 - dx) + at(left + 1, top) * dx;
    const b = at(left, top + 1) * (1 - dx) + at(left + 1, top + 1) * dx;
    return a * (1 - dy) + b * dy;
  };
}
