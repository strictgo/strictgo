package a

type callback func()

var global = func() {}

func localDeclarations(dependency string) {
	helper := func() { println(dependency) } // want `anonymous function assigned to local variable "helper"`
	helper()
	var typed callback = func() {} // want `anonymous function assigned to local variable "typed"`
	typed()
	var (
		grouped, named = (func() {}), operation // want `anonymous function assigned to local variable "grouped"`
	)
	grouped()
	named()
	converted := callback(func() {}) // want `anonymous function assigned to local variable "converted"`
	converted()
}

func reassign(parameter func()) {
	var helper func()
	helper, parameter = func() {}, func() {} // want `anonymous function assigned to local variable "helper"` `anonymous function assigned to local variable "parameter"`
	helper()
	parameter()
	parameter, count := func() {}, 1 // want `anonymous function assigned to local variable "parameter"`
	parameter()
	println(count)
	use(func() {
		helper = func() {} // want `anonymous function assigned to local variable "helper"`
		helper()
	})
}

func directUses() {
	use(func() {})
	go func() {}()
	defer func() {}()
	func() {}()
	handler := identity(func() {})
	handler()
	named := operation
	named()
	left, right := pair()
	left()
	right()
	_ = func() {}
	global = func() {}
	var storage struct{ action func() }
	storage.action = func() {}
	storage.action()
}

func use(fn func())             { fn() }
func operation()                {}
func identity(fn func()) func() { return fn }
func pair() (func(), func())    { return func() {}, operation }
