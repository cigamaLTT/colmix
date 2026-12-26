// Gọi API của server, và các kiểu dữ liệu server trả về.
import type { Three } from './mau.ts';

export type User = { id: number; name: string; role: 'admin' | 'operator'; mustChange: boolean; disabled: boolean; devices: string[] };
export type Device = { id: string; name: string; createdAt: string; revokedAt: string; lastSeen: number };
export type Recipe = { id: number; name: string; c: number; m: number; y: number; mine: boolean };
export type Batch = {
  device: string; commandId: string; label: string; state: string; error: string;
  gram: Three; target: Three; finishedAt: string; user: string;
};
export type Alert = { id: number; device: string; kind: string; detail: string; startedAt: string; endedAt: string };
export type AuditLine = { at: string; user: string; action: string; detail: string };
export type Telemetry = {
  commandId: string; label: string; state: string; error: string; tray: 'MISSING' | 'DIRTY' | 'CLEAN';
  trayGram: number; weight: number; gram: Three; target: Three; level: Three;
};

// Máy là máy gì và hệ số hiệu chuẩn đang dùng, máy tự báo lên lúc vừa nối
export type Config = {
  stirSeconds?: number; // firmware cũ không gửi
  firmware: string; simulated: boolean; ready: boolean;
  scaleZero: number; scalePerGram: number; trayGram: number; gramPerPercent: Three; stopEarly: Three;
};

// Hết phiên đăng nhập thì cả trang quay về màn hình đăng nhập
export const SIGNED_OUT = 'het-phien';

export async function api<T>(method: string, path: string, body?: unknown): Promise<T> {
  let response: Response;
  try {
    response = await fetch('/api/' + path, { method, body: body === undefined ? undefined : JSON.stringify(body) });
  } catch {
    throw new Error('Không nối được tới server.');
  }
  if (response.status === 401 && path !== 'login') dispatchEvent(new Event(SIGNED_OUT));
  if (!response.ok) {
    const text = (await response.text()).trim();
    throw new Error(text.charAt(0).toUpperCase() + text.slice(1) + '.');
  }
  return response.json();
}
