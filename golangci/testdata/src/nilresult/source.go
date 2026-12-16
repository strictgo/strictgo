package nilresult

type client struct{}

func result(err error) (*client, error) {
	return &client{}, err // want "both returned values may be non-nil"
}
