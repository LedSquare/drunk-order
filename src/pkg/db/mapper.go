package db

func NullIfEmpty(v string) *string {
	if v == "" {
		return nil
	}

	return &v
}

func EmptyIfNull(v *string) string {
	if v == nil {
		return ""
	}

	return *v
}
