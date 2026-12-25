"""Refresh eFuse read latch, using Espressif's read opcode. Never program fuses."""
import time,json
from pathlib import Path
from esptool.targets.esp32 import ESP32ROM
from espefuse.efuse.esp32.mem_definition import EfuseDefineRegisters
r=EfuseDefineRegisters(); esp=ESP32ROM('/dev/ttyUSB0',115200)
def wait_idle():
 end=time.monotonic()+3
 while time.monotonic()<end:
  if esp.read_reg(r.EFUSE_REG_CMD)==0: return
 raise TimeoutError('eFuse read controller did not become idle')
report={}
try:
 esp.connect()
 report['before']=[hex(esp.read_reg(r.DR_REG_EFUSE_BASE+4*i)) for i in range(7)]
 wait_idle()
 assert r.EFUSE_CONF_READ==0x5aa5 and r.EFUSE_CMD_READ==1
 esp.write_reg(r.EFUSE_REG_CONF,r.EFUSE_CONF_READ)
 esp.write_reg(r.EFUSE_REG_CMD,r.EFUSE_CMD_READ)
 wait_idle()
 report['after']=[hex(esp.read_reg(r.DR_REG_EFUSE_BASE+4*i)) for i in range(7)]
 report['mac']=':'.join(f'{v:02x}' for v in esp.read_mac())
 report['description']=esp.get_chip_description()
finally:
 Path('logs/efuse-read-refresh.json').write_text(json.dumps(report,indent=2))
 print(json.dumps(report,indent=2))
 esp.hard_reset(); esp._port.close()
