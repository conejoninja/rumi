package main

import (
	"image/color"
	"machine"
	"time"

	"github.com/aykevl/ledsgo"
	"tinygo.org/x/drivers/ws2812"
)

const LEDS = 84
const STEPS = 300

var (
	ws     ws2812.Device
	button machine.Pin

	leds                 []color.RGBA
	activity             bool
	old_pressed, pressed bool

	lightBlue = color.RGBA{R: 100, G: 150, B: 255}
	lightPink = color.RGBA{R: 255, G: 150, B: 200}
	black     = color.RGBA{R: 0, G: 0, B: 0}
)

func main() {
	button = machine.D7
	button.Configure(machine.PinConfig{Mode: machine.PinInput})

	neo := machine.D2
	neo.Configure(machine.PinConfig{Mode: machine.PinOutput})
	ws = ws2812.New(neo)

	leds = make([]color.RGBA, LEDS)

	for {
		fire(lightPink)
		fire(lightBlue)
		breathing(lightPink)
		breathing(lightBlue)
		rainbow()
		fire(color.RGBA{R: 255})
	}
}
func breathing(c color.RGBA) {
	step := 0
	phase := float32(0)
	for {
		phase = float32(step) / STEPS

		breathingEffect(c, black, phase)

		step++
		if step >= STEPS {
			step = 0
		}

		if getDebouncedInput() {
			break
		}
		time.Sleep(16 * time.Millisecond)
	}
}

func rainbow() {
	var k uint16
	for {
		for i := 0; i < LEDS; i++ {
			leds[i] = getRainbowRGB(uint8((i*256)/LEDS) + uint8(k))
		}
		ws.WriteColors(leds)
		k = (k + 1) % 255

		if getDebouncedInput() {
			break
		}

		time.Sleep(16 * time.Millisecond)
	}
}

func getRainbowRGB(i uint8) color.RGBA {
	if i < 85 {
		return color.RGBA{i * 3, 255 - i*3, 0, 255}
	} else if i < 170 {
		i -= 85
		return color.RGBA{255 - i*3, 0, i * 3, 255}
	}
	i -= 170
	return color.RGBA{0, i * 3, 255 - i*3, 255}
}

func getDebouncedInput() bool {
	pressed = button.Get()
	if old_pressed && !pressed {
		old_pressed = false
		return true
	} else if !old_pressed && pressed {
		old_pressed = true
	}
	return false
}

func breathingEffect(color1, color2 color.RGBA, phase float32) {
	brightness := (1.0 - cos(phase*2*3.14159)) / 2.0

	currentColor := interpolateColor(color1, color2, phase)

	for i := 0; i < LEDS; i++ {
		leds[i].R = uint8(float32(currentColor.R) * brightness)
		leds[i].G = uint8(float32(currentColor.G) * brightness)
		leds[i].B = uint8(float32(currentColor.B) * brightness)
		leds[i].A = 255
	}
	ws.WriteColors(leds)

}

func interpolateColor(c1, c2 color.RGBA, factor float32) color.RGBA {
	return color.RGBA{
		R: uint8(float32(c1.R)*(1-factor) + float32(c2.R)*factor),
		G: uint8(float32(c1.G)*(1-factor) + float32(c2.G)*factor),
		B: uint8(float32(c1.B)*(1-factor) + float32(c2.B)*factor),
		A: 255,
	}
}

func cos(x float32) float32 {
	for x > 3.14159 {
		x -= 2 * 3.14159
	}
	for x < -3.14159 {
		x += 2 * 3.14159
	}

	x2 := x * x
	return 1.0 - x2/2.0 + x2*x2/24.0 - x2*x2*x2/720.0
}

func fire(c color.RGBA) {
	step := uint16(0)
	for {
		for ledIndex := uint8(0); ledIndex < LEDS; ledIndex++ {
			fireDoubled(ledIndex, c, step)
		}
		ws.WriteColors(leds)
		step++
		if getDebouncedInput() {
			break
		}
		time.Sleep(16 * time.Millisecond)
	}
}

//go:inline
func fireDoubled(index uint8, fireColor color.RGBA, step uint16) {
	var intensityIndex uint8
	var noiseIndex uint16

	if index <= 41 {
		intensityIndex = index
		noiseIndex = step*32 - uint16(intensityIndex)*64
	} else {
		intensityIndex = 83 - index
		noiseIndex = step*32 - uint16(intensityIndex)*64 + 0x1234
	}

	heat := uint8(ledsgo.Noise1AVR(noiseIndex) >> 8)
	cooling := intensityIndex * 6
	if heat < cooling {
		heat = 0
	} else {
		heat -= cooling
	}

	leds[index] = coloredFlame(heat, fireColor)
}

//go:inline
func coloredFlame(index uint8, fireColor color.RGBA) color.RGBA {
	if index < 128 {
		c := ledsgo.ApplyAlpha(fireColor, index*2)
		c.A = 255
		return c
	}
	if index < 224 {
		c1 := ledsgo.ApplyAlpha(fireColor, 255-uint8(uint32(index-128)*8/3))
		c2 := ledsgo.ApplyAlpha(color.RGBA{255, 255, 0, 255}, uint8(uint32(index-128)*8/3))
		return color.RGBA{c1.R + c2.R, c1.G + c2.G, c1.B + c2.B, 255}
	}
	return color.RGBA{255, 255, (index - 224) * 8, 255}
}
