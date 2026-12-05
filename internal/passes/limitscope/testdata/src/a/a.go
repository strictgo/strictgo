package a

import (
	"errors"
	"fmt"
)

func base() error {
	err := f() // want `inline err assignment and check to reduce scope`
	if err != nil {
		return err
	}
	return nil
}

func inlinedAndNotInlined() error {
	if err := f(); err != nil {
		return err
	}
	err := f() // want `inline err assignment and check to reduce scope`
	if err != nil {
		return err
	}
	return nil
}

func multipleResultParameter() error {
	s, err := g()
	if err != nil {
		return err
	}
	fmt.Println(s)
	return nil
}

func checksDifferentError(other error) error {
	err := f()
	if other != nil {
		return err
	}
	return nil
}

func usedAfterCheck() error {
	err := f()
	if err != nil {
		fmt.Println(err)
	}
	return err
}

func capturedAfterCheck() func() error {
	err := f()
	if err != nil {
		fmt.Println(err)
	}
	return func() error { return err }
}

func shadowedNil(nil error) error {
	err := f()
	if err != nil {
		return err
	}
	return nil
}

func usedInElse() error {
	err := f() // want `inline err assignment and check to reduce scope`
	if nil != (err) {
		return err
	} else {
		fmt.Println(err)
	}
	return nil
}

func shadowedAfterCheck() error {
	err := f() // want `inline err assignment and check to reduce scope`
	if err != nil {
		return err
	}
	{
		err := f()
		return err
	}
}

func f() error {
	return errors.New("failed")
}

func g() (string, error) {
	return "", errors.New("failed")
}
