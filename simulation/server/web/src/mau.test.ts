// Chạy: npm test
import assert from 'node:assert/strict';
import { test } from 'node:test';
import { colorAt, fromRatio, recipeOf, sum, type Three } from './mau.ts';

test('mọi điểm trên đĩa đều ra tỉ lệ hợp lệ, tổng đúng 100', () => {
  for (let x = -1; x <= 1; x += 0.02) {
    for (let y = -1; y <= 1; y += 0.02) {
      const recipe = recipeOf(colorAt(x, y));
      assert.equal(sum(recipe), 100);
      assert.ok(recipe.every((part) => part === 0 || (part >= 2 && part <= 100)), String(recipe));
    }
  }
});

test('màu đã lưu chọn lại ra đúng tỉ lệ cũ', () => {
  const saved: Three[] = [
    [0, 75, 25], [0, 30, 70], [0, 10, 90], [20, 0, 80], [60, 0, 40], [85, 0, 15],
    [85, 15, 0], [60, 40, 0], [25, 75, 0], [40, 35, 25], [40, 8, 52], [64, 24, 12],
  ];
  for (const ratio of saved) assert.deepEqual(recipeOf(fromRatio(ratio)), ratio);
});
