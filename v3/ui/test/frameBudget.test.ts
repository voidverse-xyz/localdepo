import assert from 'node:assert/strict';
import { test } from 'node:test';
import { FrameBudget, surfaceSize } from '../src/frameBudget.ts';

test('limits animated pixels on HiDPI displays and preserves small viewport detail', () => {
  assert.deepEqual(surfaceSize(1280, 800, 1, 1), { width: 1280, height: 800 });
  assert.deepEqual(surfaceSize(390, 844, 3, 1), { width: 585, height: 1266 });
  for (const width of [1920, 3840]) {
    const size = surfaceSize(width, width * 9 / 16, 2, 1);
    assert.ok(size.width * size.height <= 1_442_000);
    assert.ok(Math.abs(size.width / size.height - 16 / 9) < 0.002);
  }
});

test('adapts after sustained missed frames and ignores one-off stalls', () => {
  const budget = new FrameBudget();
  for (const ms of [650, 60, 40, ...Array(60).fill(16.67)]) {
    assert.equal(budget.sample(ms), false);
  }
  assert.equal(budget.quality, 1);
  const adjustments = Array.from({ length: 120 }, () => budget.sample(34)).filter(Boolean);
  assert.equal(adjustments.length, 2);
  assert.equal(budget.quality, 0.64);
});

test('very slow clients can still reduce their rendering load', () => {
  const budget = new FrameBudget();
  assert.equal(budget.sample(700), false);
  assert.equal(budget.sample(480), false);
  assert.equal(budget.sample(320), false);
  assert.equal(budget.sample(310), true);
  assert.equal(budget.quality, 0.8);
});
