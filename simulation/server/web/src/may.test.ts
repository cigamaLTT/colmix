import assert from 'node:assert/strict';
import { test } from 'node:test';
import type { Telemetry } from './api.ts';
import { madeBy } from './chu.ts';
import { isMixing, next, noMachine } from './may.ts';
import type { LiveEvent } from './truc-tiep.ts';

const telemetry = (state: string, commandId: string, gram: number): LiveEvent => ({
  type: 'telemetry', device: 'may-01',
  data: { state, commandId, weight: gram, gram: [gram, 0, 0], target: [50, 0, 0] } as unknown as Telemetry,
});

test('biểu đồ gom điểm theo từng mẻ, mẻ mới thì vẽ lại từ đầu', () => {
  let machine = next(noMachine, telemetry('PUMP_C', 'w-1', 0), 1000, () => 1000);
  machine = next(machine, telemetry('PUMP_C', 'w-1', 20), 3000, () => 1000);
  assert.deepEqual(machine.points, [{ time: 0, gram: 0, color: 0 }, { time: 2, gram: 20, color: 0 }]);
  assert.equal(machine.lastRise, 3000);

  machine = next(machine, telemetry('DONE', 'w-1', 50), 5000, () => 1000);
  assert.equal(isMixing(machine.status), false);
  assert.equal(machine.points.length, 2, 'pha xong thì giữ nguyên biểu đồ');

  machine = next(machine, telemetry('STIR', 'w-2', 30), 9000, () => 9000);
  assert.deepEqual(machine.points, [{ time: 0, gram: 30, color: -1 }]);
});

test('nhật ký chỉ giữ 200 dòng cuối', () => {
  let machine = noMachine;
  for (let i = 0; i < 300; i++) machine = next(machine, { type: 'log', device: 'may-01', data: `dòng ${i}` }, 0, () => 0);
  assert.equal(machine.logs.esp.length, 200);
  assert.equal(machine.logs.esp.at(-1)!.text, 'dòng 299');
});

test('ai đã pha mẻ này', () => {
  assert.equal(madeBy({ user: 'lan', commandId: 'w-1' }), 'lan');
  assert.equal(madeBy({ user: '', commandId: 'l-1' }), 'Bấm tại máy');
  assert.equal(madeBy({ user: '', commandId: 'w-1' }), 'Không rõ người pha');
});
