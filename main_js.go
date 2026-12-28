// The portable practice demo uses the very same Go recognizer and command
// catalog. No Windows input, process access or OS actions are linked into it.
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
	var stroke Stroke
	js.Global().Set("deckRead", js.FuncOf(func(_ js.Value, _ []js.Value) any {
		m := model(c)
		m["demo"] = true
		return asJS(m)
	}))
	js.Global().Set("deckSave", js.FuncOf(func(_ js.Value, a []js.Value) any {
		var v Config
		if json.Unmarshal([]byte(js.Global().Get("JSON").Call("stringify", a[0]).String()), &v) != nil || v.validate() != nil {
			return "Invalid configuration"
		}
		c = v
		stroke = Stroke{}
		return ""
	}))
	js.Global().Set("deckTry", js.FuncOf(func(_ js.Value, a []js.Value) any {
		return asJS(c.result(c.Active, &stroke, a[0].String(), a[1].Float(), a[2].Float()))
	}))
	select {}
}
