import type { Scene } from './effects';
import { distantSky } from './sky';

const colors = ['#bbdfff', '#81aaff', '#ffdfa7', '#e2caff', '#f0f7ff'];

function starSprite(color: string, rays: boolean) {
  const sprite = document.createElement('canvas');
  sprite.width = sprite.height = 80;
  const ctx = sprite.getContext('2d')!;
  ctx.translate(40, 40);
  const glow = ctx.createRadialGradient(0, 0, 0, 0, 0, 40);
  glow.addColorStop(0, '#ffffff');
  glow.addColorStop(0.09, '#ffffff');
  glow.addColorStop(0.13, color);
  glow.addColorStop(0.2, color + '8f');
  glow.addColorStop(0.42, color + '28');
  glow.addColorStop(1, color + '00');
  ctx.fillStyle = glow;
  ctx.fillRect(-40, -40, 80, 80);
  if (rays) {
    ctx.fillStyle = color + '95';
    for (let i = 0; i < 4; i++) {
      ctx.rotate(Math.PI / 2);
      ctx.beginPath();
      ctx.moveTo(-1.35, 0);
      ctx.lineTo(0, i % 2 ? 38 : 21);
      ctx.lineTo(1.35, 0);
      ctx.fill();
    }
  }
  return sprite;
}

function streakSprite(color: string) {
  const sprite = document.createElement('canvas');
  sprite.width = 128;
  sprite.height = 16;
  const ctx = sprite.getContext('2d')!;
  const stripe = ctx.createLinearGradient(0, 0, 128, 0);
  stripe.addColorStop(0, color + '00');
  stripe.addColorStop(0.55, color + '50');
  stripe.addColorStop(0.94, color + 'e0');
  stripe.addColorStop(1, '#ffffff');
  ctx.fillStyle = stripe;
  ctx.shadowColor = color;
  ctx.shadowBlur = 4;
  ctx.beginPath();
  ctx.moveTo(0, 8);
  ctx.lineTo(128, 5);
  ctx.lineTo(128, 11);
  ctx.fill();
  return sprite;
}

function newStar(width: number, height: number, initial: boolean) {
  // Start each point far ahead of the camera. Vary the depth so distant stars
  // drift slowly while the nearest ones race past the edge of the viewport.
  const x = Math.random() - 0.5;
  const y = Math.random() - 0.5;
  const depth = initial ? Math.random() * 0.95 + 0.05 : 1;
  const spread = initial ? depth : 0.025 + 0.94 * Math.random() ** 1.65;
  const luminosity = Math.random();
  const color = Math.random() < 0.34 ? 4 : Math.floor(Math.random() * 4);
  return {
    x: x * width * spread, y: y * height * spread, depth,
    brightness: 0.32 + 0.68 * luminosity,
    velocity: 0.035 + 0.2 * Math.random() ** 2,
    phase: Math.random() * 2 * Math.PI,
    radius: 0.48 + 1.16 * luminosity ** 5,
    color, rays: luminosity > 0.93,
  };
}

export function starfield(width: number, height: number): Scene {
  const sky = distantSky(width, height);
  const heads = colors.map((color) => starSprite(color, false));
  const flares = colors.map((color) => starSprite(color, true));
  const streaks = colors.map(streakSprite);
  const count = Math.min(1450, Math.max(190, Math.round(width * height / 840)));
  const stars = Array.from({ length: count }, () => newStar(width, height, true));
  const diagonal = Math.hypot(width, height);
  let flight = 0;
  let elapsed = 0;

  return (ctx, { delta, speed, density, trails, nebula }) => {
    elapsed += delta;
    const launch = Math.max(0, 1 - elapsed / 2.7);
    const velocity = speed * (1.05 + launch * launch * 2.8);
    flight += velocity * delta;
    const driftX = Math.sin(flight * 0.095);
    const driftY = Math.sin(flight * 0.137);
    const cx = width * (0.5 + 0.04 * driftX);
    const cy = height * (0.5 + 0.032 * driftY);

    ctx.globalAlpha = nebula;
    ctx.drawImage(sky.clouds, width * (-0.06 + 0.012 * driftX), height * (-0.06 + 0.01 * driftY),
      width * 1.12, height * 1.12);
    ctx.globalAlpha = 0.19 + density * 0.61;
    ctx.drawImage(sky.dust, width * (-0.06 + 0.022 * driftX), height * (-0.06 + 0.019 * driftY));

    const visible = Math.round(stars.length * (0.12 + density * 0.88));
    for (let i = 0; i < visible; i++) {
      const star = stars[i];
      const rate = velocity * star.velocity;
      star.depth -= rate * delta;
      const z = Math.max(0.002, star.depth);
      const dx = star.x / z;
      const dy = star.y / z;
      const x = cx + dx;
      const y = cy + dy;
      if (z <= 0.012 || x < -25 || x > width + 25 || y < -25 || y > height + 25) {
        stars[i] = newStar(width, height, false);
        continue;
      }

      const flicker = 0.91 + Math.sin(flight * 1.3 + star.phase) * 0.09;
      const fade = Math.min(1, (1 - z) * 7);
      const opacity = star.brightness * flicker * fade;
      const size = star.radius * Math.min(3.1, 0.55 + 0.32 / z);
      const stretch = rate * trails * 0.22;
      const radius = Math.hypot(dx, dy);
      const length = Math.min(diagonal * 0.14, radius * stretch / (z + stretch));
      if (length > 1.8) {
        const thickness = Math.max(2.25, size * 2.25);
        ctx.globalAlpha = opacity * Math.min(1, length / 7);
        ctx.save();
        ctx.transform(dx / radius, dy / radius, -dy / radius, dx / radius, x, y);
        ctx.drawImage(streaks[star.color], -length, -thickness / 2, length, thickness);
        ctx.restore();
      }
      ctx.globalAlpha = opacity;
      if (size < 0.72) {
        ctx.fillStyle = colors[star.color];
        ctx.fillRect(x, y, size * 1.65, size * 1.65);
      } else {
        const halo = size * (star.rays ? 6 : 4);
        const sprite = star.rays ? flares[star.color] : heads[star.color];
        ctx.drawImage(sprite, x - halo, y - halo, halo * 2, halo * 2);
      }
    }
    ctx.globalAlpha = 1;
  };
}
