package binding

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestDefaultBinding(t *testing.T) {
	assert.Equal(t, JSON, Default(http.MethodPost, MIMEJSON))
	assert.Equal(t, XML, Default(http.MethodPost, MIMEXML))
	assert.Equal(t, ProtoBuf, Default(http.MethodPost, MIMEPROTOBUF))
	assert.Equal(t, MsgPack, Default(http.MethodPost, MIMEMSGPACK))
	assert.Equal(t, YAML, Default(http.MethodPost, MIMEYAML))
	assert.Equal(t, TOML, Default(http.MethodPost, MIMETOML))
	assert.Equal(t, FormMultipart, Default(http.MethodPost, MIMEMultipartPOSTForm))
	assert.Equal(t, Form, Default(http.MethodGet, MIMEPOSTForm))
}

func TestValidate(t *testing.T) {
	var obj struct {
		Field string `validate:"required"`
	}
	obj.Field = ""
	err := validate(obj)
	assert.Error(t, err)

	obj.Field = "value"
	err = validate(obj)
	assert.NoError(t, err)
}
