// Đổi các mã máy gửi lên thành chữ cho người đọc.
export const STATES: Record<string, string> = {
  IDLE: 'Sẵn sàng',
  CHECK: 'Kiểm tra mức màu',
  TARE: 'Trừ bì',
  PUMP_C: 'Đang bơm xanh lơ',
  PUMP_M: 'Đang bơm hồng',
  PUMP_Y: 'Đang bơm vàng',
  SETTLE: 'Chờ cân ổn định',
  STIR: 'Đang khuấy',
  TEST: 'Đang thử động cơ',
  DONE: 'Hoàn thành',
  STOPPED: 'Đã dừng',
  ERROR: 'Có lỗi',
  POWER_LOSS: 'Mất điện giữa mẻ',
};
export const PUMP_STATES = ['PUMP_C', 'PUMP_M', 'PUMP_Y'];
export const REST_STATES = ['IDLE', 'DONE', 'STOPPED', 'ERROR', 'TEST']; // TEST: quay thử động cơ, không phải đang pha

// Máy gửi mã lỗi ngắn, không dấu. Vế sau là việc cần làm.
const ERRORS: Record<string, [string, string]> = {
  'Thieu xanh lo': ['Thiếu xanh lơ', 'Châm thêm rồi pha lại.'],
  'Thieu mau hong': ['Thiếu hồng', 'Châm thêm rồi pha lại.'],
  'Thieu mau vang': ['Thiếu vàng', 'Châm thêm rồi pha lại.'],
  'Loi cam bien C': ['Cảm biến mức ngăn xanh lơ hỏng hoặc đứt dây', 'Kiểm tra dây rồi pha lại.'],
  'Loi cam bien M': ['Cảm biến mức ngăn hồng hỏng hoặc đứt dây', 'Kiểm tra dây rồi pha lại.'],
  'Loi cam bien Y': ['Cảm biến mức ngăn vàng hỏng hoặc đứt dây', 'Kiểm tra dây rồi pha lại.'],
  'Nghet ong/het mau': ['Nghẹt ống hoặc hết màu', 'Kiểm tra ống và bình rồi pha lại.'],
  'Mat so can': ['Mất số cân', 'Kiểm tra dây từ Nano sang ESP32, nguồn của Nano và dây của cân. Máy đã tắt bơm.'],
  'Driver qua tai': ['Mạch lái động cơ báo quá tải', 'Kiểm tra bơm hoặc motor khuấy có bị kẹt, dây động cơ có chạm nhau.'],
  'Khay bi nhac ra': ['Khay bị nhấc ra', 'Máy đã tắt bơm.'],
  'Loi bo nho flash': ['Không ghi được vào bộ nhớ của máy', 'Máy chưa bơm gì.'],
  // Lý do máy từ chối lệnh
  'Dang pha me khac': ['Máy đang pha mẻ khác', ''],
  'Chua dat khay': ['Chưa đặt khay', ''],
  'Khay con mau': ['Khay còn nhiều màu, pha thêm sẽ tràn', 'Hãy đổ đi.'],
  'Day bo nho': ['Máy đang giữ 40 mẻ chưa gửi được', 'Chờ gửi xong rồi pha tiếp.'],
  'Cong thuc sai': ['Tỉ lệ ba màu không đúng', ''],
  'Chua hieu chuan': ['Máy chưa hiệu chuẩn', 'Quản trị viên vào Cài đặt máy để hiệu chuẩn.'],
  'So giay sai': ['Thời gian khuấy từ 0 đến 1800 giây', ''],
  'Lenh la': ['Máy không hiểu lệnh này', 'Firmware của máy có thể cũ hơn web.'],
  'So gam sai': ['Khối lượng phải từ 10 đến 5000 g', ''],
  'Can khong doi so': ['Số trên cân không đổi', 'Kiểm tra vật đã đặt lên chưa và dây của cân.'],
  'Can dang rung': ['Cân đang rung', 'Chờ yên rồi làm lại.'],
  'Khay qua nhe': ['Cân chưa thấy khay', 'Đặt khay lên rồi làm lại. Nếu đã đặt, làm lại từ bước 1.'],
  'Co me 5-300 g': ['Cỡ mẻ phải từ 5 đến 300 g', ''],
};
export const errorText = (code: string) => ERRORS[code]?.[0] ?? code;
export const errorAdvice = (code: string) => ERRORS[code]?.[1] ?? '';

// Cảnh báo: chữ và việc cần làm cho từng loại (xem alerts.go)
const ALERTS: Record<string, [string, string]> = {
  offline: ['Mất liên lạc với máy', 'Kiểm tra điện và Wi-Fi. Mẻ đang pha dở vẫn chạy đến hết và gửi kết quả sau. Có mạng lại mới pha được mẻ mới.'],
  'low-c': ['Sắp hết xanh lơ', 'Châm thêm.'],
  'low-m': ['Sắp hết hồng', 'Châm thêm.'],
  'low-y': ['Sắp hết vàng', 'Châm thêm.'],
  'sensor-c': ['Cảm biến mức ngăn xanh lơ hỏng hoặc đứt dây', 'Kiểm tra dây.'],
  'sensor-m': ['Cảm biến mức ngăn hồng hỏng hoặc đứt dây', 'Kiểm tra dây.'],
  'sensor-y': ['Cảm biến mức ngăn vàng hỏng hoặc đứt dây', 'Kiểm tra dây.'],
};
type AlertCode = { kind: string; detail: string };
export function alertText({ kind, detail }: AlertCode) {
  if (kind === 'batch') return `Mẻ lỗi: ${(STATES[detail] ?? errorText(detail)).toLowerCase()}`;
  return ALERTS[kind]?.[0] ?? kind;
}
export const alertAdvice = ({ kind, detail }: AlertCode) => (kind === 'batch' ? errorAdvice(detail) : ALERTS[kind]?.[1] ?? '');

// Bản máy cũ có nút: mẻ bấm tại máy có mã bắt đầu bằng "l-". Mẻ đặt từ trước khi có tài khoản thì không biết ai pha.
export const madeBy = (batch: { user: string; commandId: string }) =>
  batch.user || (batch.commandId.startsWith('l-') ? 'Bấm tại máy' : 'Không rõ người pha');

export function shortDate(text: string) {
  const [year, month, date] = text.slice(0, 10).split('-');
  return `${date}/${month}/${year}`;
}

// '2026-12-25 10:41:46' thành '10:41 25/12/2026'
export function shortTime(text: string) {
  return `${text.slice(11, 16)} ${shortDate(text)}`;
}
