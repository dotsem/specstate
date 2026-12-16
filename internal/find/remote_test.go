package find

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestWebURL(t *testing.T) {
	const want = "https://github.com/o/r"
	for name, remote := range map[string]string{
		"https":           "https://github.com/o/r.git\n",
		"https no suffix": "https://github.com/o/r",
		"https with user": "https://user@github.com/o/r.git",
		"scp style":       "git@github.com:o/r.git",
		"ssh url":         "ssh://git@github.com/o/r.git",
	} {
		t.Run(name, func(t *testing.T) { assert.Equal(t, want, webURL(remote)) })
	}
	for name, remote := range map[string]string{
		"other host": "git@gitlab.com:o/r.git",
		"local path": "/srv/git/r.git",
		"empty":      "",
	} {
		t.Run(name, func(t *testing.T) { assert.Empty(t, webURL(remote)) })
	}
}
