package evaluator

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/dop251/goja"
)

type Evaluator struct {
	vm *goja.Runtime
}

func New() *Evaluator {
	vm := goja.New()

	// Set up some utility functions for JavaScript execution
	vm.Set("console", map[string]interface{}{
		"log": func(args ...interface{}) {
			fmt.Println(args...)
		},
	})

	return &Evaluator{vm: vm}
}

func (e *Evaluator) Execute(command string, data interface{}) (interface{}, error) {
	// Convert data to JSON and parse it in JavaScript
	jsonData, err := json.Marshal(data)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal data: %v", err)
	}

	// Set up the data as a global variable
	_, err = e.vm.RunString(fmt.Sprintf("var $ = %s;", string(jsonData)))
	if err != nil {
		return nil, fmt.Errorf("failed to set data: %v", err)
	}

	// Transform jq-like syntax to JavaScript
	jsCode := e.transformToJavaScript(command)

	// Execute the JavaScript code
	result, err := e.vm.RunString(jsCode)
	if err != nil {
		return nil, fmt.Errorf("JavaScript execution error: %v", err)
	}

	// Convert result back to Go interface
	return result.Export(), nil
}

func (e *Evaluator) transformToJavaScript(command string) string {
	// Handle simple $ case
	if command == "$" {
		return "$"
	}

	// Transform jq-like syntax to JavaScript
	js := command

	// Handle property access: $.field -> $.field
	// Handle array access: $[0] -> $[0]
	// Handle function calls: function($) -> function($)

	// For now, pass through most expressions as JavaScript is quite compatible
	// Special cases can be added here as needed

	// Transform some jq-specific functions to JavaScript equivalents
	js = strings.ReplaceAll(js, "length($)", "$.length")
	js = strings.ReplaceAll(js, "keys($)", "Object.keys($)")
	js = strings.ReplaceAll(js, "values($)", "Object.values($)")

	// Handle array methods
	if strings.Contains(js, "first($)") {
		js = strings.ReplaceAll(js, "first($)", "$[0]")
	}
	if strings.Contains(js, "last($)") {
		js = strings.ReplaceAll(js, "last($)", "$[$.length - 1]")
	}

	// For functions like head, tail, we'll need more complex transformations
	// For now, return the basic transformation
	return js
}