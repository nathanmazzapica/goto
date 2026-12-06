package marker

import (
	"strings"
)

func Add(key, path string, markers MarkerMap) (MarkerMap, error) {
	if strings.Contains(key, ":") {
		return markers, ErrInvalidName
	}

	if strings.Contains(path, ":") {
		return markers, ErrInvalidPath
	}

	if _, ok := markers[key]; !ok {
		markers[key] = Marker{Name: key, Path: path, Usage: 0}
		return markers, nil
	}

	return markers, ErrAlreadyExists
}
