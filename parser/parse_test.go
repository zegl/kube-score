package parser

import (
	"fmt"
	"io"
	"os"
	"strings"
	"testing"

	ks "github.com/zegl/kube-score/domain"

	"github.com/stretchr/testify/assert"
)

func TestParse(t *testing.T) {
	cases := []struct {
		fname    string
		expected error
	}{
		{
			"testdata/invalid-yaml.yaml",
			fmt.Errorf("Failed to parse /v1, Kind=Service: err=json: cannot unmarshal string into Go struct field ServicePort.spec.ports.nodePort of type int32"),
		}, {
			"testdata/valid-yaml.yaml",
			nil,
		},
	}

	parser, err := New(nil)
	assert.NoError(t, err)

	for _, tc := range cases {
		fp, err := os.Open(tc.fname)
		assert.Nil(t, err)
		_, err = parser.ParseFiles(
			[]ks.NamedReader{fp},
		)
		if tc.expected == nil {
			assert.Nil(t, err)
		} else {
			assert.Equal(t, tc.expected.Error(), err.Error())
		}
	}
}

func TestFileLocationHelm(t *testing.T) {
	doc := `# Source: app1/templates/deployment.yaml
kind: Deployment
apiVersion: apps/v1
metadata:
  name: foo
spec:
  template:
    metadata:
      labels:
        foo: bar`

	fl := detectFileLocation("someName", 1, []byte(doc))
	assert.Equal(t, "app1/templates/deployment.yaml", fl.Name)
	assert.Equal(t, 1, fl.Line)
}

func TestFileLocation(t *testing.T) {
	doc := `kind: Deployment
apiVersion: apps/v1
metadata:
  name: foo
spec:
  template:
    metadata:
      labels:
        foo: bar`

	fl := detectFileLocation("someName", 123, []byte(doc))
	assert.Equal(t, "someName", fl.Name)
	assert.Equal(t, 123, fl.Line)
}

type namedReader struct {
	io.Reader
	name string
}

func (n namedReader) Name() string {
	return n.name
}

func TestParseDocumentSeparators(t *testing.T) {
	const service = "apiVersion: v1\nkind: Service\nmetadata:\n  name: foo\n"

	cases := map[string]string{
		"plain":                  "---",
		"trailing space":         "--- ",
		"trailing tab":           "---\t",
		"comment":                "--- # second",
		"windows trailing space": "--- \r",
	}

	for name, separator := range cases {
		t.Run(name, func(t *testing.T) {
			parser, err := New(nil)
			assert.NoError(t, err)

			doc := separator + "\n" + service + separator + "\n" + service
			objects, err := parser.ParseFiles([]ks.NamedReader{
				namedReader{strings.NewReader(doc), "services.yaml"},
			})
			assert.NoError(t, err)

			var lines []int
			for _, s := range objects.Services() {
				lines = append(lines, s.FileLocation().Line)
			}
			assert.Equal(t, []int{2, 7}, lines)
		})
	}
}
