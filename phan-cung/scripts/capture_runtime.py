import serial,time,sys
from pathlib import Path
baud=int(sys.argv[1]) if len(sys.argv)>1 else 115200
seconds=float(sys.argv[2]) if len(sys.argv)>2 else 25
prefix=sys.argv[3] if len(sys.argv)>3 else 'runtime'
s=serial.Serial(port=None,baudrate=baud,timeout=.1); s.port='/dev/ttyUSB0';s.dtr=False;s.rts=False;s.open()
s.rts=True;time.sleep(.15);s.reset_input_buffer();s.rts=False
end=time.monotonic()+seconds;data=bytearray()
while time.monotonic()<end: data.extend(s.read(4096))
s.close(); Path(f'logs/{prefix}.bin').write_bytes(data);Path(f'logs/{prefix}.txt').write_text(data.decode(errors='replace'))
print(data.decode(errors='replace'))
