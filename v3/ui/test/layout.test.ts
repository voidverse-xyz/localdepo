import assert from 'node:assert/strict';
import { test } from 'node:test';
import { filtered, orderedTiles, needsFlow, serviceURL, imageURL, resizeTile, placement, moveTile, arrangeTiles, editableGrid, sameGrid } from '../src/layout.ts';

const services = [
  { id: 'first', name: 'Cinema', url: 'http://cinema.local', enabled: true, source: 'manual' },
  { id: 'second', name: 'Albums', url: 'https://photos.local', enabled: false, source: 'manual' },
] as const;
const grid = [
  { i: 'first', x: 6, y: 0, w: 4, h: 2 },
  { i: 'second', x: 0, y: 0, w: 6, h: 2 },
];

test('grid uses saved visual order, filters orphan slots and leaves the source alone', () => {
  const result = orderedTiles([...grid, { ...grid[0], i: 'missing' }], [...services]);
  assert.deepEqual(result.map((row) => row.service.id), ['second', 'first']);
  assert.equal(grid[0].i, 'first');
  assert.equal(needsFlow(grid), false);
  assert.equal(needsFlow([...grid, { ...grid[1], i: 'overlap' }]), true);
});

test('searches names and addresses and keeps hidden entries editable', () => {
  assert.equal(filtered([...services], ' CINEMA ', false).length, 1);
  assert.equal(filtered([...services], 'photos', false).length, 0);
  assert.equal(filtered([...services], 'photos', true).length, 1);
});

test('legacy links and icons are safe to render', () => {
  assert.equal(serviceURL('javascript:alert(1)'), null);
  assert.equal(serviceURL('https://user:password@example.test'), null);
  assert.equal(imageURL('//example.test/icon'), undefined);
  assert.equal(imageURL('/uploads/old.png'), '/uploads/old.png');
});

test('resizing snaps within the ten columns and shifts only obstructing tiles down', () => {
  const original = { i: 'a', x: 2, y: 0, w: 3, h: 2 };
  const tiles = [
    original,
    { i: 'b', x: 5, y: 0, w: 5, h: 2 },
    { i: 'c', x: 5, y: 2, w: 5, h: 2 },
    { i: 'd', x: 0, y: 2, w: 2, h: 2 },
  ];
  const larger = resizeTile(original, 1.1, 0.9);
  const change = placement(tiles, original, larger);
  assert.deepEqual({ ...change.rows }, { b: 3, c: 5 });
  assert.equal(change.width, 4);
  assert.equal(change.height, 3);
  assert.deepEqual(resizeTile(original, 99, 99), { ...original, w: 8, h: 12 });
  assert.deepEqual(resizeTile(original, -99, -99), { ...original, w: 0.75, h: 1 });
  assert.equal(tiles[1].y, 0);
});

test('moving and resizing two tiles is cumulative and leaves the saved grid untouched', () => {
  const firstEdit = arrangeTiles(grid, moveTile(grid[0], -3, 2));
  const secondEdit = arrangeTiles(firstEdit, resizeTile(firstEdit[1], 2, 1));
  assert.deepEqual(secondEdit, [
    { i: 'first', x: 3, y: 3, w: 4, h: 2 },
    { i: 'second', x: 0, y: 0, w: 8, h: 3 },
  ]);
  assert.equal(sameGrid(grid, secondEdit), false);
  assert.equal(firstEdit[0].y, 2);
  assert.equal(grid[0].y, 0);
  assert.equal(needsFlow(secondEdit), false);
  assert.deepEqual(moveTile(grid[0], 5, -4), grid[0]);
});

test('overlapping 0.1.1 tiles are separated in the draft without changing the original', () => {
  const original = [grid[0], { ...grid[1], x: 5 }];
  assert.equal(needsFlow(original), true);
  assert.equal(needsFlow(editableGrid(original)), false);
  assert.equal(original[1].x, 5);
  assert.equal(editableGrid(grid), grid);
});

test('quarter steps snap independently on both axes and respect fractional neighbors', () => {
  const a = { i: 'a', x: 0, y: 0, w: 2.5, h: 1.25 };
  const b = { i: 'b', x: 2.5, y: 0.5, w: 2.5, h: 2 };
  assert.equal(needsFlow([a, b]), false);
  const moved = moveTile(a, 0.29, 0.35);
  assert.deepEqual(moved, { ...a, x: 0.25, y: 0.25 });
  assert.equal(needsFlow([moved, b]), true);
  assert.equal(arrangeTiles([a, b], moved)[1].y, 1.5);
  assert.equal(resizeTile(a, 0.2, 0).w, 2.75);
});
