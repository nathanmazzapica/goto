package marker

import (
	"fmt"
)

var (
	ErrAlreadyExists = fmt.Errorf("marker already exists")
	ErrInvalidName   = fmt.Errorf("marker names cannot contain ':'")
	ErrInvalidPath   = fmt.Errorf("marker paths cannot contain ':'")
	ErrDoesntExist   = fmt.Errorf("marker does not exist")
)

type Marker struct {
	Name  string
	Path  string
	Usage int
}

type MarkerMap map[string]Marker
