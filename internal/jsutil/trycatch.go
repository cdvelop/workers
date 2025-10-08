package jsutil

import (
	"syscall/js"

	"github.com/cdvelop/tinystring"
)

func TryCatch(fn js.Func) (js.Value, error) {
	fnResultVal := js.Global().Call("tryCatch", fn)
	resultVal := fnResultVal.Get("result")
	errorVal := fnResultVal.Get("error")
	if !errorVal.IsUndefined() {
		return js.Value{}, tinystring.Err(errorVal.String())
	}
	return resultVal, nil
}
