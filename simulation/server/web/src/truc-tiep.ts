// Nhận dữ liệu trực tiếp từ server qua WebSocket.
import { useEffect, useEffectEvent, useState } from 'react';
import { api, type Config, type Telemetry } from './api.ts';

export type LiveEvent = { device: string } & (
  | { type: 'status'; data: string } // online hoặc offline
  | { type: 'telemetry'; data: Telemetry }
  | { type: 'config'; data: Config }
  | { type: 'reply'; data: { ok: boolean; error: string } } // máy có nhận lệnh vừa gửi không
  | { type: 'result'; data: unknown } // có mẻ mới trong lịch sử
  | { type: 'alert'; data: null } // danh sách cảnh báo vừa đổi
  | { type: 'log'; data: string }
  | { type: 'mqtt'; data: { time: string; way: string; topic: string; text: string } }
);

// device rỗng là nghe mọi máy (không có nhật ký). Trả về true khi đang nối được tới server.
export function useLive(device: string, onEvent: (event: LiveEvent) => void, onOpen?: () => void) {
  const [connected, setConnected] = useState(false);
  const handle = useEffectEvent(onEvent);
  const opened = useEffectEvent(() => onOpen?.());

  useEffect(() => {
    let socket: WebSocket;
    let timer = 0;
    let closed = false;
    function connect() {
      socket = new WebSocket(`${location.origin.replace('http', 'ws')}/ws?may=${encodeURIComponent(device)}`);
      socket.onopen = () => {
        setConnected(true);
        opened();
      };
      socket.onmessage = (message) => handle(JSON.parse(message.data));
      // Mất kết nối thì 2 giây sau nối lại. Hỏi /api/me để biết có phải do hết phiên không
      socket.onclose = () => {
        if (closed) return;
        setConnected(false);
        api('GET', 'me').catch(() => {});
        timer = window.setTimeout(connect, 2000);
      };
    }
    connect();
    return () => {
      closed = true;
      clearTimeout(timer);
      socket.close();
    };
  }, [device]);

  return connected;
}
