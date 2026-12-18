package main

import "syscall/js"

// Running in a dedicated worker lets the page cancel a large render
// immediately, even while a sample is in progress.
func main() {
	var f *film
	var output []byte
	js.Global().Set("traceStart", js.FuncOf(func(_ js.Value, args []js.Value) any {
		w := args[1].Int()
		start, end := args[5].Int(), args[6].Int()
		f = newBand(makeScene(args[0].String() == "room", args[2].Float(), args[3].Float()), w, w*9/16, args[4].Int(), start, end)
		output = f.pixels[(start-f.top)*w*4 : (end-f.top)*w*4]
		return nil
	}))
	js.Global().Set("tracePass", js.FuncOf(func(_ js.Value, args []js.Value) any {
		for range args[0].Int() {
			f.pass()
		}
		f.resolve()
		dst := js.Global().Get("Uint8Array").New(len(output))
		js.CopyBytesToJS(dst, output)
		return dst
	}))
	select {}
}
