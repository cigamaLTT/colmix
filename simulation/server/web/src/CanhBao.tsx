// Trang cảnh báo: chuyện đang xảy ra ở các máy, và những chuyện đã qua.
import { api, type Alert, type Device } from './api.ts';
import { alertAdvice, alertText, shortTime } from './chu.ts';

type Props = { alerts: Alert[]; devices: Device[]; reload(): Promise<unknown> };

export function CanhBao({ alerts, devices, reload }: Props) {
  const names = Object.fromEntries(devices.map((device) => [device.id, device.name]));
  const open = alerts.filter((alert) => !alert.endedAt);
  const past = alerts.filter((alert) => alert.endedAt);
  const seen = (alert: Alert) => api('POST', `devices/${alert.device}/seen`).then(reload).catch(() => {});
  return (
    <>
      <header><h1>Cảnh báo</h1></header>
      <main>
        <section className="card list">
          <h2>Đang xảy ra</h2>
          {open.length === 0 && <p>Mọi máy đều ổn.</p>}
          <ul className="alerts">
            {open.map((alert) => (
              <li key={alert.id}>
                <div>
                  <b className="bad">{alertText(alert)}</b>
                  <p><a href={`#/may/${alert.device}`}>{names[alert.device] ?? alert.device}</a>, từ {shortTime(alert.startedAt)}. {alertAdvice(alert)}</p>
                </div>
                {alert.kind === 'batch' && <button type="button" onClick={() => seen(alert)}>Đã xem</button>}
              </li>
            ))}
          </ul>
        </section>
        {past.length > 0 && (
          <section className="card list">
            <h2>Đã qua</h2>
            <ul className="alerts">
              {past.map((alert) => (
                <li key={alert.id}>
                  <div>
                    {alertText(alert)}
                    <p>{names[alert.device] ?? alert.device}, {shortTime(alert.startedAt)} đến {shortTime(alert.endedAt)}</p>
                  </div>
                </li>
              ))}
            </ul>
          </section>
        )}
      </main>
    </>
  );
}
