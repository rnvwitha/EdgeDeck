// Browser test harness only. No Windows input or OS actions are linked.
package main

import (
	"encoding/json"
	"syscall/js"
)

func asJS(v any) any {
	b, _ := json.Marshal(v)
	return js.Global().Get("JSON").Call("parse", string(b))
}
func main() {
	c := defaults()
	c.TestOnly = true
	var stroke Stroke
	js.Global().Set("deckRead", js.FuncOf(func(_ js.Value, _ []js.Value) any {
		m := model(c)

		return asJS(m)
	}))
	js.Global().Set("deckSave", js.FuncOf(func(_ js.Value, a []js.Value) any {
		var v Config
		if json.Unmarshal([]byte(js.Global().Get("JSON").Call("stringify", a[1]).String()), &v) != nil || v.validate() != nil {
			return "Invalid configuration"
		}
		c = v
		stroke = Stroke{}
		return ""
	}))
	js.Global().Set("deckPad", js.FuncOf(func(_ js.Value, a []js.Value) any {
		return asJS(c.result(c.Active, &stroke, a[1].String(), a[2].Float(), a[3].Float()))
	}))
	select {}
}
