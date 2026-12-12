import json,random,struct
from pathlib import Path
from esptool.targets.esp32 import ESP32ROM
esp=ESP32ROM('/dev/ttyUSB0',115200)
report={}
try:
 esp.connect()
 addrs={'rom_magic':0x40001000,'uart_div':0x3ff40014,'peripheral_clock':0x3ff000c0,'peripheral_reset':0x3ff000c4,'efuse0':0x3ff5a000,'efuse_mac_low':0x3ff5a004,'efuse_mac_high':0x3ff5a008}
 report['registers']={name:hex(esp.read_reg(addr)) for name,addr in addrs.items()}
 # Small scratch area inside the region used by esptool's flasher BSS.
 base=0x3ffb0000; count=64
 original=[esp.read_reg(base+4*i) for i in range(count)]
 rng=random.Random(20261203)
 patterns=[[0x55555555]*count,[0xaaaaaaaa]*count,[rng.getrandbits(32) for _ in range(count)]]
 report['scratch_address']=hex(base); report['bytes_tested']=4*count; report['patterns']=[]
 try:
  for n,words in enumerate(patterns):
   payload=struct.pack('<'+'I'*count,*words)
   esp.mem_begin(len(payload),1,len(payload),base); esp.mem_block(payload,0)
   actual=[esp.read_reg(base+4*i) for i in range(count)]
   errors=[{'offset':4*i,'expected':hex(a),'actual':hex(b)} for i,(a,b) in enumerate(zip(words,actual)) if a!=b]
   report['patterns'].append({'pattern':n,'mismatch_count':len(errors),'examples':errors[:4]})
 finally:
  payload=struct.pack('<'+'I'*count,*original)
  esp.mem_begin(len(payload),1,len(payload),base); esp.mem_block(payload,0)
  report['restored']=all(esp.read_reg(base+4*i)==v for i,v in enumerate(original))
finally:
 Path('logs/ram-test.json').write_text(json.dumps(report,indent=2))
 print(json.dumps(report,indent=2))
 esp.hard_reset(); esp._port.close()
