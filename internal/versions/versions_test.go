package versions

import "testing"

func TestPinnedVersionsAreDefined(t *testing.T) {
	for name, val := range map[string]string{
		"OpenCode": OpenCode,
	} {
		if val == "" {
			t.Errorf("%s must not be empty", name)
		}
	}
}
