// Only the decorative layer is scaled. Positions and speed stay in CSS pixels.
const maxPixels = 1_440_000;
const qualitySteps = [1, 0.8, 0.64];

export function surfaceSize(width: number, height: number, pixelRatio: number, quality: number) {
  const scale = Math.min(pixelRatio, 1.5, Math.sqrt(maxPixels / (width * height))) * quality;
  return {
    width: Math.max(1, Math.round(width * scale)),
    height: Math.max(1, Math.round(height * scale)),
  };
}

// Measure sustained late frames rather than reacting to an occasional slow
// input event. Keep the chosen quality until the viewport changes.
export class FrameBudget {
  private level = 0;
  private duration = 0;
  private frames = 0;
  private late = 0;

  get quality() {
    return qualitySteps[this.level];
  }

  sample(ms: number) {
    if (this.level === qualitySteps.length - 1 || ms <= 0) return false;
    this.duration += Math.min(ms, 250);
    this.frames++;
    if (ms > 24) this.late++;
    if (this.duration < 1000) return false;

    const overloaded = this.late >= 4 && this.late / this.frames > 0.18;
    this.duration = this.frames = this.late = 0;
    if (overloaded) this.level++;
    return overloaded;
  }
}
