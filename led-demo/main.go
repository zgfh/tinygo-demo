package main

import (
	"machine"
	"time"
)

func main() {
    led := machine.GPIO13
    led2 := machine.GPIO12
    led.Configure(machine.PinConfig{Mode: machine.PinOutput})
    led2.Configure(machine.PinConfig{Mode: machine.PinOutput})
    for {
        led.Low()
        led2.Low()
        time.Sleep(time.Millisecond * 500)

        led.High()
        led2.High()
        time.Sleep(time.Millisecond * 500)
    }
}
