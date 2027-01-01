//go:build js && wasm

package main

import (
	"circuitcraft/internal/sim"
	"syscall/js"
)

func main() {
	js.Global().Set("circuitCraftStep", js.FuncOf(func(_ js.Value, args []js.Value) any {
		if len(args) != 1 {
			return "{}"
		}
		result, err := sim.Exchange([]byte(args[0].String()))
		if err != nil {
			return `{"Error":"frame"}`
		}
		return string(result)
	}))
	select {}
}
