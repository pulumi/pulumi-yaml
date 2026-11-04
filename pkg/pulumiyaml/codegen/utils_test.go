// Copyright 2026, Pulumi Corporation.  All rights reserved.

package codegen

import (
	"strings"
	"testing"

	"github.com/pulumi/pulumi/pkg/v3/codegen/hcl2/syntax"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestConvertTrivia(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		pcl      string
		expected string
	}{
		{
			name:     "line comments",
			pcl:      "// a\n// b\nx = 1\n",
			expected: "# a\n# b",
		},
		{
			name:     "blank line between comments",
			pcl:      "// a\n\n// b\nx = 1\n",
			expected: "# a\n\n# b",
		},
		{
			name:     "block comment",
			pcl:      "/* a\n b */\n// c\nx = 1\n",
			expected: "# a\n# b\n# c",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			p := syntax.NewParser()
			require.NoError(t, p.ParseFile(strings.NewReader(tt.pcl), "main.pp"))
			require.False(t, p.Diagnostics.HasErrors(), p.Diagnostics.Error())
			file := p.Files[0]
			attr := file.Body.Attributes["x"]
			tokens := file.Tokens.ForNode(attr).(*syntax.AttributeTokens)

			assert.Equal(t, tt.expected, BlockSyntax{Leading: tokens.Name.LeadingTrivia}.HeadComment())
		})
	}
}
