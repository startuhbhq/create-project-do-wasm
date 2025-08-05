package main

import (
	"syscall/js"
)

func tommaso(this js.Value, args []js.Value) interface{} {
	println("here")
	// direction := js.Global().Get("direction").String()
	accessToken := js.Global().Get("accessToken").String()
	projectName := js.Global().Get("projectName").String()

	options := map[string]interface{}{
		"method": "POST",
		"headers": map[string]interface{}{
			"Authorization": "Bearer " + accessToken,
			"Content-Type":  "application/json",
		},
		"body": js.Global().Get("JSON").Call("stringify", map[string]interface{}{
			"name":        projectName,
			"purpose":     "Web Application",
			"environment": "Development",
		}),
	}

	promise := js.FuncOf(func(this js.Value, args []js.Value) interface{} {
		resolve := args[0]
		reject := args[1]

		js.Global().Call("fetch", "https://api.digitalocean.com/v2/projects", js.ValueOf(options)).
			Call("then", js.FuncOf(func(this js.Value, args []js.Value) interface{} {
				resp := args[0]
				resp.Call("json").Call("then", js.FuncOf(func(this js.Value, args []js.Value) interface{} {
					projectID := args[0].Get("project").Get("id")
					resolve.Invoke(projectID)
					return nil
				}))
				return nil
			})).
			Call("catch", js.FuncOf(func(this js.Value, args []js.Value) interface{} {
				reject.Invoke(args[0])
				return nil
			}))

		return nil
	})

	return js.Global().Get("Promise").New(promise)
}

func main() {
	println("there")
	js.Global().Set("tommaso", js.FuncOf(tommaso))
	println("thereasda")
	select {} // keep alive
}
