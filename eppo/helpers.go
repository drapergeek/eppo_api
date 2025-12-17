package eppo

// String returns a pointer to the given string value.
// Useful for optional parameters that require *string.
func String(v string) *string {
	return &v
}

// Int returns a pointer to the given int value.
// Useful for optional parameters that require *int.
func Int(v int) *int {
	return &v
}

// Bool returns a pointer to the given bool value.
// Useful for optional parameters that require *bool.
func Bool(v bool) *bool {
	return &v
}

// StringValue returns the value of the string pointer or empty string if nil.
func StringValue(v *string) string {
	if v == nil {
		return ""
	}
	return *v
}

// IntValue returns the value of the int pointer or 0 if nil.
func IntValue(v *int) int {
	if v == nil {
		return 0
	}
	return *v
}

// BoolValue returns the value of the bool pointer or false if nil.
func BoolValue(v *bool) bool {
	if v == nil {
		return false
	}
	return *v
}
