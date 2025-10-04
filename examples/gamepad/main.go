package main

import (
	"image/color"
	"machine"
	"time"

	"tinygo.org/x/bluetooth"
	"tinygo.org/x/drivers/uc8151"
	"tinygo.org/x/tinyfont"
	"tinygo.org/x/tinyfont/freemono"
)

var (
	adapter = bluetooth.DefaultAdapter

	// Custom service to avoid pairing
	keyService bluetooth.Service
	keyChar    bluetooth.Characteristic

	lastButtonStates = [5]bool{false, false, false, false, false}
	buttonPins       = [5]machine.Pin{machine.BUTTON_A, machine.BUTTON_B, machine.BUTTON_C, machine.BUTTON_UP, machine.BUTTON_DOWN}

	isConnected = false

	// Custom service to avoid pairing
	keyServiceUUID = bluetooth.NewUUID([16]byte{0xa0, 0xb4, 0x00, 0x01, 0x92, 0x6d, 0x4d, 0x61, 0x98, 0xdf, 0x8c, 0x5c, 0x62, 0xee, 0x53, 0x72})
	keyCharUUID    = bluetooth.NewUUID([16]byte{0xa0, 0xb4, 0x00, 0x02, 0x92, 0x6d, 0x4d, 0x61, 0x98, 0xdf, 0x8c, 0x5c, 0x62, 0xee, 0x53, 0x72})

	display uc8151.Device
	black   = color.RGBA{1, 1, 1, 255}
	white   = color.RGBA{0, 0, 0, 255}
)

const WIDTH = 296
const HEIGHT = 128

func main() {
	time.Sleep(2 * time.Second)

	led3v3 := machine.ENABLE_3V3
	led3v3.Configure(machine.PinConfig{Mode: machine.PinOutput})
	led3v3.High()

	machine.SPI0.Configure(machine.SPIConfig{
		Frequency: 12000000,
		SCK:       machine.EPD_SCK_PIN,
		SDO:       machine.EPD_SDO_PIN,
	})

	display = uc8151.New(machine.SPI0, machine.EPD_CS_PIN, machine.EPD_DC_PIN, machine.EPD_RESET_PIN, machine.EPD_BUSY_PIN)
	display.Configure(uc8151.Config{
		Rotation: uc8151.ROTATION_270,
		Speed:    uc8151.MEDIUM,
		Blocking: true,
	})

	display.ClearBuffer()
	tinyfont.WriteLine(&display, &freemono.Bold12pt7b, 10, 50, "Connect to", black)
	tinyfont.WriteLine(&display, &freemono.Bold12pt7b, 10, 70, "*Badger Gamepad*", black)
	display.Display()
	display.WaitUntilIdle()

	println("Starting Badger2040W BLE as gamepad...")

	setupButtons()

	must("enable BLE stack", adapter.Enable())

	adapter.SetConnectHandler(func(device bluetooth.Device, connected bool) {
		if connected {
			println("Connected device:", device.Address.String())
			isConnected = true
		} else {
			println("Disconnected device")
			isConnected = false
		}
	})

	setupBLEService()
	setupAdvertising()
	for {
		handleButtons()
		time.Sleep(50 * time.Millisecond)
	}
}

func setupButtons() {
	buttonPins[0].Configure(machine.PinConfig{Mode: machine.PinInputPulldown})
	buttonPins[1].Configure(machine.PinConfig{Mode: machine.PinInputPulldown})
	buttonPins[2].Configure(machine.PinConfig{Mode: machine.PinInputPulldown})
	buttonPins[3].Configure(machine.PinConfig{Mode: machine.PinInputPulldown})
	buttonPins[4].Configure(machine.PinConfig{Mode: machine.PinInputPulldown})
}

func setupBLEService() {
	must("add service", adapter.AddService(&bluetooth.Service{
		UUID: keyServiceUUID,
		Characteristics: []bluetooth.CharacteristicConfig{
			{
				Handle: &keyChar,
				UUID:   keyCharUUID,
				Value:  []byte{0x01, 0x01},
				Flags:  bluetooth.CharacteristicNotifyPermission,
			},
		},
	}))

	println("BLE service configured")
}

func setupAdvertising() {
	adv := adapter.DefaultAdvertisement()
	must("config adv", adv.Configure(bluetooth.AdvertisementOptions{
		LocalName:    "Badger Gamepad",
		ServiceUUIDs: []bluetooth.UUID{keyServiceUUID},
		Interval:     bluetooth.NewDuration(100 * time.Millisecond),
	}))
	must("start adv", adv.Start())
	println("Advertising 'Badger Gamepad'")
}

func handleButtons() {
	currentButtonStates := [5]bool{}
	for i := range buttonPins {
		currentButtonStates[i] = buttonPins[i].Get()
	}

	for i := 0; i < 5; i++ {
		if currentButtonStates[i] != lastButtonStates[i] {
			if currentButtonStates[i] {
				sendButton(0x01, byte(i+1))
			} else {
				sendButton(0x02, byte(i+1))
			}
		}
	}

	lastButtonStates = currentButtonStates
}

func sendButton(action, buttonID byte) {
	if !isConnected {
		return
	}

	data := []byte{action, buttonID}

	n, err := keyChar.Write(data)
	if err != nil {
		println("Error sending press event:", err.Error())
	} else {
		println("Press event sent", buttonID, action, n)
	}
}

func must(action string, err error) {
	if err != nil {
		panic("failed to " + action + ": " + err.Error())
	}
}
