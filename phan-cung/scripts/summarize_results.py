from pathlib import Path
import re,json
files={'wifi':'diagnostics-wifi-ap-runtime','ble':'diagnostics-ble-runtime','classic':'diagnostics-classic-runtime'}
results={}
for name,prefix in files.items():
 raw=Path(f'logs/{prefix}.txt').read_text()
 start=raw.find('DIAGNOSTICS_BEGIN')
 assert start>=0 and 'DIAGNOSTICS_END' in raw, f'Incomplete run: {name}'
 clean=raw[start:]
 Path(f'logs/{prefix}-clean.txt').write_text(clean)
 assert 'RAM_64K PASS heap_integrity=1' in clean
 assert re.search(r'DUAL_CORE .* match=1',clean)
 results[name]={'completed':True,'ram_64k':'PASS','heap_integrity':'PASS','dual_core':'PASS','temporary_mac': 'TEMPORARY_BASE_MAC err=0' in clean,'evidence':f'logs/{prefix}-clean.txt'}
 if name=='wifi':
  results[name]['nearby_networks']=int(re.search(r'WIFI_SCAN count=(\d+)',clean)[1])
  results[name]['softap_initialized']='WIFI_SOFTAP_INIT ok=1' in clean
 if name=='ble':
  results[name]['initialized']='BLE_INIT ok=1' in clean
  results[name]['nearby_advertisers']=int(re.search(r'BLE_SCAN count=(\d+)',clean)[1])
 if name=='classic': results[name]['spp_initialized']='BT_CLASSIC_SPP_INIT ok=1' in clean
results['limitations']=['External pin functions and bus links not tested','Wi-Fi and Bluetooth peer data links not tested','Factory eFuse/MAC remains all zero','PSRAM presence not verified with default board configuration','Short functional checks only; no long-term stability or power measurement']
Path('logs/results.json').write_text(json.dumps(results,indent=2))
print(json.dumps(results,indent=2))
