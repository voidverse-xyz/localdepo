import type { Background } from './types';
import { snowfall } from './snow';
import { starfield } from './starfield';

interface Frame {
  time: number;
  delta: number;
  density: number;
  speed: number;
  wind: number;
  trails: number;
  nebula: number;
}

export type Scene = (context: CanvasRenderingContext2D, frame: Frame) => void;

function rainfall(width: number, height: number): Scene {
  const count = Math.min(420, Math.max(50, Math.ceil(width * height / 3800)));
  const drops = Array.from({ length: count }, () => ({
    x: Math.random() * width, y: Math.random() * height, size: 0.6 + Math.random() * 1.2,
  }));
  return (ctx, { delta, density, speed, wind }) => {
    ctx.strokeStyle = '#84bdec';
    ctx.globalAlpha = 0.48;
    ctx.lineWidth = 1;
    ctx.beginPath();
    const visible = count * (0.23 + 0.77 * density);
    for (let i = 0; i < visible; i++) {
      const drop = drops[i];
      drop.y += delta * speed * 330 * drop.size;
      drop.x += wind * speed * delta * 70;
      if (drop.x < -20 || drop.x > width + 20 || drop.y > height + 20) {
        drop.x = Math.random() * width;
        drop.y = -15;
      }
      ctx.moveTo(drop.x, drop.y);
      ctx.lineTo(drop.x - wind * 4, drop.y - drop.size * 14);
    }
    ctx.stroke();
    ctx.globalAlpha = 1;
  };
}

const scenes = { starfield, snow: snowfall, rain: rainfall };

export function animate(canvas: HTMLCanvasElement, type: Exclude<Background['effect']['type'], 'none'>) {
  const ctx = canvas.getContext('2d');
  if (!ctx) return;
  const reduced = matchMedia('(prefers-reduced-motion: reduce)');
  const state: Frame = {
    time: 0, delta: 0, density: 0.6, speed: 1, wind: 0, trails: 1, nebula: 0.85,
  };
  let scene: Scene | undefined;
  let last = 0;
  let frame = 0;
  let width = 0;
  let height = 0;
  let speed = 1;

  const draw = (now: number) => {
    if (document.hidden || !scene) return;
    state.delta = last ? Math.min(0.05, (now - last) / 1000) : 0;
    state.speed = reduced.matches ? 0 : speed;
    state.time += state.delta * state.speed;
    last = now;
    ctx.clearRect(0, 0, width, height);
    scene(ctx, state);
    if (state.speed > 0) frame = requestAnimationFrame(draw);
  };

  const resume = () => {
    cancelAnimationFrame(frame);
    last = 0;
    draw(performance.now());
  };

  const resize = new ResizeObserver(() => {
    width = canvas.clientWidth;
    height = canvas.clientHeight;
    if (!width || !height) return;
    const ratio = Math.min(devicePixelRatio, 2);
    canvas.width = Math.round(width * ratio);
    canvas.height = Math.round(height * ratio);
    ctx.setTransform(ratio, 0, 0, ratio, 0, 0);
    scene = scenes[type](width, height);
    resume();
  });
  resize.observe(canvas);
  document.addEventListener('visibilitychange', resume);
  reduced.addEventListener('change', resume);

  return {
    update(options: Record<string, number>) {
      state.density = Math.min(1, Math.max(0, options.density ?? 0.6));
      state.wind = Math.min(3, Math.max(0, options.wind ?? 1.5)) - 1.5;
      state.trails = Math.min(3, Math.max(0, options.trails ?? 1));
      state.nebula = Math.min(1, Math.max(0, options.nebula ?? 0.85));
      speed = Math.min(3, Math.max(0, options.speed ?? 1));
      resume();
    },
    stop() {
      resize.disconnect();
      cancelAnimationFrame(frame);
      document.removeEventListener('visibilitychange', resume);
      reduced.removeEventListener('change', resume);
    },
  };
}
