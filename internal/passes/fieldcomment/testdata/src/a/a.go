package a

// A struct-level doc comment does not document any fields.
type sparse struct {
	// Label appears in the UI. // want "field comment is inconsistent"
	Label string
	Count int
	Ready bool
}

type trailing struct {
	Name string
	Port int /* The listen port. */
}

type mixed struct {
	// Name is a display name. // want "field comment is inconsistent"
	Name string
	Port int // Port is the listen port.
}

type documented struct {
	// Name is a display name.
	Name string
	// Port is the listen port.
	Port int
	open bool
}

type allDocumented struct {
	Name string // Name is a display name.
	Port int    // Port is the listen port.
}

type unadorned struct {
	// Network settings, not documentation for the next field.

	Host string
	Port int
}

type single struct {
	Name string // Name is a display name.
}

type empty struct{}

var config struct {
	Address string
	Inner   struct {
		// Enabled controls feature access. // want "field comment is inconsistent"
		Enabled bool
		Timeout int
	}
}

type embedded struct {
	// Common fields. // want "field comment is inconsistent"
	unadorned
	Depth int
}

type withDirective struct {
	//lint:ignore TEST The following field has no prose documentation.
	Name string
	Port int
}

type contract interface {
	// A method comment is not a struct field comment.
	First()
	Second()
}
