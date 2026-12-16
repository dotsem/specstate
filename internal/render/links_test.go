package render

import (
	"bytes"
	"testing"

	"github.com/dotsem/specstate/internal/spec"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestTableLinks(t *testing.T) {
	link := func(n string) string {
		return "\x1b]8;;https://github.com/o/r/pull/" + n + "\x1b\\#" + n + "\x1b]8;;\x1b\\"
	}
	specs := []spec.Spec{
		// the status repeats the PR number: only the PR column may be linked
		{Number: "0001", Title: "A", Status: "done (#4)", PR: []string{"4", "12"}},
		{Number: "0002", Title: "B", Status: "draft\n"},
		{Number: "0003", Title: "C", Status: "done", PR: []string{"x\x1b"}},
	}

	var plain, linked bytes.Buffer
	require.NoError(t, Table(&plain, specs, ""))
	require.NoError(t, Table(&linked, specs, "https://github.com/o/r"))

	want := bytes.Replace(plain.Bytes(), []byte("#4, #12"), []byte(link("4")+", "+link("12")), 1)
	assert.Equal(t, string(want), linked.String())
}
