PUMP CYCLE TEST

Board: ESP32 Dev Module, Arduino ESP32 core 4.0.0.
GPIO25 -> DRV8833 IN1; GPIO26 -> DRV8833 IN2.
GND common; ESP32 powered by USB.
Motor driver receives 9 V from XL4016; nSLEEP held high externally.

Sequence (repeats automatically after startup):
FORWARD             IN1=1 IN2=0   3000 ms
STOP_AFTER_FORWARD  IN1=0 IN2=0   2000 ms
REVERSE             IN1=0 IN2=1   3000 ms
STOP_AFTER_REVERSE  IN1=0 IN2=0   2000 ms

Serial: 115200 baud, 8N1. Each transition prints timestamp, cycle,
state, digital GPIO readback and requested duration.
No Wi-Fi/Bluetooth or MAC override is needed by this program.

Build and flash from workspace:
  ./scripts/pump_cycle.sh
Monitor:
  ./check.sh monitor
Exit monitor: Ctrl+]. Opening a monitor may restart the board.

The program starts automatically and repeats while ESP32 is powered.
Connecting motor power mid-cycle may start the pump in either direction.
Software logs verify the running program and GPIO readback only;
physical motor direction, flow and driver output require observation.
The two-second LOW/LOW interval separates every direction change.
To cut motor power, disconnect the external adapter.

12 V adapter goes upstream into the converters; driver VM stays at 9 V.
DRV8833 recommended motor supply is 2.7–10.8 V:
https://www.ti.com/lit/ds/symlink/drv8833.pdf

Original firmware backup remains in backups/original-flash.bin.
Current firmware is the pump test, not the restored original firmware.
