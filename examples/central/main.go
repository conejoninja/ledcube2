package main

import (
	"tinygo.org/x/bluetooth"
)

// UUIDs del servicio Badger Keys (deben coincidir exactamente)
var (
	keyServiceUUID = bluetooth.NewUUID([16]byte{0xa0, 0xb4, 0x00, 0x01, 0x92, 0x6d, 0x4d, 0x61, 0x98, 0xdf, 0x8c, 0x5c, 0x62, 0xee, 0x53, 0x72})
	keyCharUUID    = bluetooth.NewUUID([16]byte{0xa0, 0xb4, 0x00, 0x02, 0x92, 0x6d, 0x4d, 0x61, 0x98, 0xdf, 0x8c, 0x5c, 0x62, 0xee, 0x53, 0x72})
)

// Variables globales
var (
	adapter         = bluetooth.DefaultAdapter
	connectedDevice bluetooth.Device
	keyChar         bluetooth.DeviceCharacteristic
	isConnected     = false
	pressedKeys     = make(map[byte]bool) // Tracking de teclas presionadas
)

func main() {
	println("🎮 Badger2040W BLE Central Receiver")
	println("Convierte BLE a USB HID")

	must("habilitar BLE", adapter.Enable())
	println("🔍 Buscando 'Badger Gamepad 43:43:A2:12:1F:AC'...")

	ch := make(chan bluetooth.ScanResult, 1)

	err := adapter.Scan(func(adapter *bluetooth.Adapter, result bluetooth.ScanResult) {
		println("found device:", result.Address.String(), result.RSSI, result.LocalName())
		if result.Address.String() == "43:43:A2:12:1F:AC" {
			println("✅ Encontrado Badger Gamepad:", result.Address.String())

			adapter.StopScan()
			ch <- result
		}
	})

	var device bluetooth.Device
	select {
	case result := <-ch:
		device, err = adapter.Connect(result.Address, bluetooth.ConnectionParams{})
		if err != nil {
			println(err.Error())
			return
		}

		println("connected to ", result.Address.String())
	}

	// get services
	println("discovering services/characteristics")
	srvcs, err := device.DiscoverServices([]bluetooth.UUID{keyServiceUUID})
	must("discover services", err)

	if len(srvcs) == 0 {
		panic("could not find heart rate service")
	}

	srvc := srvcs[0]

	println("found service", srvc.UUID().String())

	chars, err := srvc.DiscoverCharacteristics([]bluetooth.UUID{keyCharUUID})
	if err != nil {
		println(err)
	}

	if len(chars) == 0 {
		panic("could not find heart rate characteristic")
	}

	char := chars[0]
	println("found characteristic", char.UUID().String())

	char.EnableNotifications(func(buf []byte) {
		println("data length:", len(buf))
		for i := 0; i < len(buf); i++ {
			print(buf[i], " ")
		}
		println("-------")
	})

	select {}
}

func must(action string, err error) {
	if err != nil {
		panic("failed to " + action + ": " + err.Error())
	}
}
