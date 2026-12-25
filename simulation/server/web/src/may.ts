// Trạng thái của một máy, ghép dần từ các tin server gửi lên.
import type { Config, Telemetry } from './api.ts';
import { PUMP_STATES, REST_STATES } from './chu.ts';
import { sum } from './mau.ts';
import type { LiveEvent } from './truc-tiep.ts';

export type Point = { time: number; gram: number; color: number }; // giây, gam, màu đang bơm (-1 là không bơm)
export type LogLine = { id: number; time?: string; topic?: string; text: string };
export type Machine = {
  online: boolean;
  status: Telemetry | null; // tin telemetry mới nhất
  config: Config | null;
  jobId: string; // mẻ đang vẽ biểu đồ
  startTime: number;
  points: Point[];
  lastRise: number; // lần cuối thấy số gam tăng, để biết ống có đang chảy không
  logs: { esp: LogLine[]; down: LogLine[]; up: LogLine[] };
};

export const noMachine: Machine = {
  online: false, status: null, config: null, jobId: '', startTime: 0, points: [], lastRise: 0, logs: { esp: [], down: [], up: [] },
};

export const isMixing = (status: Telemetry | null) => status !== null && !REST_STATES.includes(status.state);

let lineId = 0;
const keep = (list: LogLine[], line: Omit<LogLine, 'id'>) => [...list.slice(-199), { id: ++lineId, ...line }];

// next trả về trạng thái mới sau một tin. startOf cho biết mẻ này bắt đầu lúc nào.
export function next(machine: Machine, { type, data }: LiveEvent, now: number, startOf: (job: string) => number): Machine {
  const { logs } = machine;
  if (type === 'status') return { ...machine, online: data === 'online' };
  if (type === 'config') return { ...machine, config: data };
  if (type === 'log') return { ...machine, logs: { ...logs, esp: keep(logs.esp, { text: data }) } };
  if (type === 'mqtt') {
    const { time, way, topic, text } = data;
    const line = { time: time.slice(0, 8), topic: topic.slice(topic.lastIndexOf('/')), text };
    const box = way.startsWith('server') ? 'down' : 'up';
    return { ...machine, logs: { ...logs, [box]: keep(logs[box], line) } };
  }
  if (type !== 'telemetry') return machine;

  const status = data;
  const rising = machine.status !== null && sum(status.gram) > sum(machine.status.gram) + 0.02;
  const result = { ...machine, status, lastRise: rising ? now : machine.lastRise };
  if (!isMixing(status)) return result;
  if (status.commandId !== machine.jobId) {
    result.jobId = status.commandId;
    result.startTime = startOf(status.commandId);
    result.points = [];
  }
  const point = {
    time: (now - result.startTime) / 1000,
    gram: Math.max(0, status.weight),
    color: PUMP_STATES.indexOf(status.state),
  };
  return { ...result, points: [...result.points, point] };
}
