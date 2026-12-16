package nolocalfunc

func local() {
	helper := func() {} // want `anonymous function assigned to local variable "helper"`
	helper()
}
