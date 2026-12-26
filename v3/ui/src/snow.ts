import type { Scene } from './effects';

function snowSprite(crystal: boolean) {
  const sprite = document.createElement('canvas');
  sprite.width = sprite.height = 48;
  const ctx = sprite.getContext('2d')!;
  ctx.translate(24, 24);
  const light = ctx.createRadialGradient(0, 0, 0, 0, 0, 24);
  light.addColorStop(0, '#ffffff');
  light.addColorStop(0.35, crystal ? '#e2f4ff30' : '#edf8ffef');
  light.addColorStop(0.73, '#96c6f344');
  light.addColorStop(1, '#96c6f300');
  ctx.fillStyle = light;
  ctx.fillRect(-24, -24, 48, 48);
  if (crystal) {
    ctx.strokeStyle = '#f5fbff';
    ctx.lineCap = 'round';
    ctx.lineWidth = 2.8;
    ctx.beginPath();
    for (let arm = 0; arm < 6; arm++) {
      ctx.moveTo(0, 0);
      ctx.lineTo(0, 20);
      ctx.moveTo(-5, 15);
      ctx.lineTo(0, 10);
      ctx.lineTo(5, 15);
      ctx.rotate(Math.PI / 3);
    }
    ctx.stroke();
  }
  return sprite;
}

export function snowfall(width: number, height: number): Scene {
  const soft = snowSprite(false);
  const crystal = snowSprite(true);
  const count = Math.min(560, Math.max(70, Math.round(width * height / 2300)));
  const flakes = Array.from({ length: count }, () => {
    const depth = Math.random() ** 1.6;
    return {
      x: Math.random() * width, y: Math.random() * height,
      depth, phase: Math.random() * Math.PI * 2,
      drift: Math.random() * 0.85 + 0.5,
      spin: (Math.random() - 0.5) * 1.2,
      crystal: depth > 0.68 && Math.random() < 0.4,
    };
  });
  return (ctx, { time, delta, density, speed, wind }) => {
    const visible = Math.floor(count * (0.12 + density * 0.88));
    const breeze = wind * 32 + Math.sin(time * 0.51) * 8;
    for (let i = 0; i < visible; i++) {
      const flake = flakes[i];
      const sway = Math.sin(time * flake.drift + flake.phase);
      flake.x += (breeze + sway * 16) * (0.45 + flake.depth) * delta * speed;
      flake.y += (16 + 59 * flake.depth) * delta * speed;
      if (flake.x < -12) flake.x += width + 24;
      if (flake.x > width + 12) flake.x -= width + 24;
      if (flake.y > height + 12) flake.y -= height + 24;
      ctx.globalAlpha = (0.38 + flake.depth * 0.6) * (0.9 + 0.1 * sway);
      const r = 1.6 + 5.8 * flake.depth;
      if (flake.crystal) {
        ctx.save();
        ctx.translate(flake.x, flake.y);
        ctx.rotate(time * flake.spin + flake.phase);
        ctx.drawImage(crystal, -r, -r, r * 2, r * 2);
        ctx.restore();
      } else {
        ctx.drawImage(soft, flake.x - r, flake.y - r, r * 2, r * 2);
      }
    }
    ctx.globalAlpha = 1;
  };
}
