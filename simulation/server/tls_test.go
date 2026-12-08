package main

import (
	"crypto/x509"
	"encoding/json"
	"encoding/pem"
	"path/filepath"
	"testing"
	"time"

	mqtt "github.com/eclipse/paho.mqtt.golang"
)

// CA phải còn nguyên khi server bật lại, nếu không mọi máy phải cài đặt lại từ đầu.
func TestGiuNguyenCA(t *testing.T) {
	path := filepath.Join(t.TempDir(), "colmix.db")
	var codes [2]string
	for i := range codes {
		store, err := openStore(path, "")
		if err != nil {
			t.Fatal(err)
		}
		if codes[i], err = store.setupCode("may-01", "khoa"); err != nil {
			t.Fatal(err)
		}
		store.db.Close()
	}
	if codes[0] != codes[1] {
		t.Error("bật lại server thì CA bị đổi")
	}
	var setup struct{ CA string }
	json.Unmarshal([]byte(codes[0]), &setup)
	if len(setup.CA) >= 1200 {
		t.Errorf("chứng chỉ dài %d byte, firmware chỉ chứa được 1199", len(setup.CA))
	}
	block, _ := pem.Decode([]byte(setup.CA))
	if block == nil {
		t.Fatal("mã cài đặt không có chứng chỉ")
	}
	if ca, err := x509.ParseCertificate(block.Bytes); err != nil || !ca.IsCA {
		t.Errorf("chứng chỉ trong mã cài đặt không phải CA: %v", err)
	}
}

func TestKhongNhanKetNoiKhongMaHoa(t *testing.T) {
	f := testFleet(t)
	id, key, _ := f.add("A")
	options := mqtt.NewClientOptions().AddBroker("tcp://" + f.broker.address).SetClientID(id).SetUsername(id).SetPassword(key)
	client := mqtt.NewClient(options.SetConnectTimeout(2 * time.Second).SetConnectRetry(false))
	token := client.Connect()
	if token.WaitTimeout(5*time.Second) && token.Error() == nil {
		client.Disconnect(0)
		t.Error("kết nối không mã hóa mà vẫn vào được")
	}
}

// Kẻ khác dựng server giả ở đúng địa chỉ, có cả tên máy và khóa: firmware phải nhận ra chứng chỉ lạ
// và không gửi gì. Rồi đổi lại chứng chỉ đúng thì nối được, để chắc là chỉ khác nhau ở chứng chỉ.
func TestMayKhongNoiServerGia(t *testing.T) {
	f := testFleet(t)
	d := newVirtualDevice(t, f, "A")
	d.powerOff()
	eventually(t, "máy rời đi", func() bool { return !f.broker.connected(d.id) })
	good := d.setup

	other := testStore(t) // server khác thì có CA khác
	ca, _, err := other.authority()
	if err != nil {
		t.Fatal(err)
	}
	var setup map[string]any
	json.Unmarshal([]byte(good), &setup)
	setup["ca"] = string(pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: ca.Raw}))
	text, _ := json.Marshal(setup)
	d.setup = string(text)
	d.powerOn("CHO=0") // có biến thêm vào thì powerOn không chờ máy nối được
	d.waitLog("Chưa nối được server, mã lỗi -2")
	time.Sleep(time.Second)
	if f.broker.connected(d.id) {
		t.Error("chứng chỉ lạ mà máy vẫn nối")
	}

	d.powerOff()
	d.setup = good
	d.powerOn()
}
