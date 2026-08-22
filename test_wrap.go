package jsonpatchx

import "fmt"

func TestFail(err error) error {
	if err == nil {
		return fmt.Errorf("test")
	}
	return fmt.Errorf("test: %v", err)
}
