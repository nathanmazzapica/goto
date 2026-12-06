package marker

func Delete(key string, markers MarkerMap) error {
	if _, ok := markers[key]; !ok {
		return ErrDoesntExist
	}

	delete(markers, key)
	return SaveMarkers(markers)
}
