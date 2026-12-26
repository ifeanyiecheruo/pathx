package pathx

// checkAll checks each of elements with checkOS.
func checkAll(kind string, elements []string) error {
	for _, element := range elements {
		if err := checkOS(kind, element); err != nil {
			return err
		}
	}
	return nil
}

// convertAll is elements, each converted with convertOS, then checked with
// checkOS.
func convertAll(kind string, elements []string) ([]string, error) {
	out := make([]string, len(elements))
	for i, element := range elements {
		out[i] = convertOS(element)
		if err := checkOS(kind, out[i]); err != nil {
			return nil, err
		}
	}
	return out, nil
}
