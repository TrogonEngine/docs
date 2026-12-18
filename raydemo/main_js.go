package main

import "syscall/js"

// Running in a dedicated worker lets the page cancel a large render
// immediately, even while a sample is in progress.
func main() {
	var f *film
	js.Global().Set("traceStart", js.FuncOf(func(_ js.Value, args []js.Value) any {
		w := args[1].Int()
		f = newFilm(makeScene(args[0].String() == "room", args[2].Float(), args[3].Float()), w, w*9/16, args[4].Int())
		return nil
	}))
	js.Global().Set("tracePass", js.FuncOf(func(_ js.Value, args []js.Value) any {
		f.pass()
		if args[0].Truthy() {
			f.resolve()
			dst := js.Global().Get("Uint8Array").New(len(f.pixels))
			js.CopyBytesToJS(dst, f.pixels)
			return dst
		}
		return nil
	}))
	select {}
}
