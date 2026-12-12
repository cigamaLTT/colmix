import serial,time,json,sys
from pathlib import Path
out=Path('logs'); results=[]
for baud in ([int(x) for x in sys.argv[1:]] or [115200,74880,9600,57600,230400,38400]):
 s=serial.Serial(port=None,baudrate=baud,timeout=.1)
 s.port='/dev/ttyUSB0'; s.dtr=False; s.rts=False; s.open()
 s.dtr=False; s.rts=True; time.sleep(.15); s.reset_input_buffer(); s.rts=False
 end=time.monotonic()+2.5; data=bytearray()
 while time.monotonic()<end: data.extend(s.read(4096))
 s.close()
 (out/f'boot-{baud}.bin').write_bytes(data)
 text=data.decode('utf-8',errors='replace')
 (out/f'boot-{baud}.txt').write_text(text)
 row={'baud':baud,'bytes':len(data),'readable_fraction':round(sum(c in (9,10,13) or 32<=c<=126 for c in data)/max(1,len(data)),3),'preview':text[:160]}
 results.append(row); print(json.dumps(row),flush=True)
(out/'boot-baud-scan.json').write_text(json.dumps(results,indent=2))
