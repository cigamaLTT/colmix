export function createMachine(view: HTMLElement): {
  // Trạng thái cần vẽ, đặt lúc nào cũng được
  goal: {
    level: number[]; gram: number; color: number[]; pump: number;
    flowing: boolean; stirring: boolean; trayAway: boolean;
  };
  writeLcd(rows: string[]): void;
  onButton(handler: (name: 'next' | 'start' | 'stop') => void): void;
  setXray(on: boolean): void;
  dispose(): void;
};
