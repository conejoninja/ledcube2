package main

import (
	"machine"

	"image/color"

	"tinygo.org/x/bluetooth"
	"tinygo.org/x/drivers/hub75"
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

var display *hub75.Device

/*
 *** CONNECTIONS ***
 * WHITE  |  B  | D9
 * BROWN  |  D  | D8
 * PURPLE | LAT | D7
 * GREEN  | OE  | D6
 * GREY   |  C  | D5
 * ORANGE |  A  | D4
 */
var (
	latPin = machine.D7
	oePin  = machine.D6
	aPin   = machine.D4
	bPin   = machine.D9
	cPin   = machine.D5
	dPin   = machine.D8
)

func main() {
	machine.SPI0.Configure(machine.SPIConfig{
		Frequency: 8000000,
		Mode:      0},
	)

	d := hub75.New(machine.SPI0, latPin, oePin, aPin, bPin, cPin, dPin)
	display = &d
	display.Configure(hub75.Config{
		Width:      192,
		Height:     32,
		RowPattern: 16,
		ColorDepth: 6,
		FastUpdate: true,
		Brightness: 100,
	})

	must("enable BLE", adapter.Enable())
	println("Searching 'Badger Gamepad 43:43:A2:12:1F:AC'...")

	ch := make(chan bluetooth.ScanResult, 1)

	err := adapter.Scan(func(adapter *bluetooth.Adapter, result bluetooth.ScanResult) {
		println("found device:", result.Address.String(), result.RSSI, result.LocalName())
		if result.Address.String() == "43:43:A2:12:1F:AC" {
			println("Found Badger Gamepad:", result.Address.String())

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
		panic("could not find gamepad service")
	}

	srvc := srvcs[0]

	println("found service", srvc.UUID().String())

	chars, err := srvc.DiscoverCharacteristics([]bluetooth.UUID{keyCharUUID})
	if err != nil {
		println(err)
	}

	if len(chars) == 0 {
		panic("could not find gamepad characteristic")
	}

	char := chars[0]
	println("found characteristic", char.UUID().String())

	char.EnableNotifications(func(buf []byte) {
		println(len(buf), "BUF")
		if buf != nil && len(buf) == 2 && buf[0] == 1 && buf[1] != 2 {
			switch buf[1] {
			case 4: // UP
				direction = 0 + directionMod
				//y--
				break
			case 1: // LEFT
				direction = 3 + directionMod
				//x--
				break
			case 5: // DOWN
				direction = 2 + directionMod
				//y++
				break
			case 3: // RIGHT
				direction = 1 + directionMod
				//x++
				break
			default:
			}

			if direction >= 4 {
				direction -= 4
			}

			movePacman(direction)
		}

	})

	resetGame()

	display.ClearDisplay()

	showRect(0, 0, 5, 5, color.RGBA{255, 0, 0, 255})
	showRect(32, 0, 5, 5, color.RGBA{0, 255, 0, 255})
	showRect(64, 0, 5, 5, color.RGBA{0, 0, 255, 255})
	showRect(96, 0, 5, 5, color.RGBA{255, 255, 0, 255})
	showRect(128, 0, 5, 5, color.RGBA{255, 0, 255, 255})

	var x, y int16
	for {
		x, y = pacmanCoords(pacman.x, pacman.y, pacman.p)
		//println(x, y, pacman.x, pacman.y, pacman.d, pacman.p, direction)
		display.SetPixel(x, y, color.RGBA{255, 255, 0, 255})

		display.Display()
	}

	pacmanGame()

}

func showRect(x, y, xsize, ysize int16, c color.RGBA) {
	for i := x; i < x+xsize; i++ {
		for j := y; j < y+ysize; j++ {
			display.SetPixel(i, j, c)
		}
	}
}

func must(action string, err error) {
	if err != nil {
		panic("failed to " + action + ": " + err.Error())
	}
}
