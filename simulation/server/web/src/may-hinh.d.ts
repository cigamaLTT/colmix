export function createMachine(view: HTMLElement): {
  // Trạng thái cần vẽ, đặt lúc nào cũng được
  goal: {
    level: number[]; gram: number; color: number[]; pump: number;
    flowing: boolean; stirring: boolean; trayAway: boolean;
  };
  setXray(on: boolean): void;
  dispose(): void;
};
