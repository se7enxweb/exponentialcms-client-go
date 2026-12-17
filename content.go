package exponentialcms

import (
	"bytes"
	"encoding/json"
)

// Field reads the field identifier of the content into v: a pointer to a value type of the contract (*Image,
// *RichText, *[]ContentReference ...) or to anything encoding/json reads. found is false when the content has no
// such field or its value is null; v is then left alone.
func (c *ContentBase) Field(identifier string, v any) (found bool, err error) {
	return readField(c.Fields, identifier, v)
}

// Field reads the field identifier of the content into v, like [ContentBase.Field].
func (c *Content) Field(identifier string, v any) (found bool, err error) {
	return readField(c.Fields, identifier, v)
}

func readField(fields map[string]json.RawMessage, identifier string, v any) (found bool, err error) {
	raw, ok := fields[identifier]
	if !ok || len(raw) == 0 || bytes.Equal(bytes.TrimSpace(raw), []byte("null")) {
		return false, nil
	}
	if err := json.Unmarshal(raw, v); err != nil {
		return true, err
	}
	return true, nil
}

// FieldReader is content whose fields can be read: [*Content] and [*ContentBase].
type FieldReader interface {
	Field(identifier string, v any) (found bool, err error)
}

// FieldValue reads the field identifier of the content as a T, like [ContentBase.Field]:
//
//	image, found, err := exponentialcms.FieldValue[exponentialcms.Image](content, "image")
func FieldValue[T any](c FieldReader, identifier string) (value T, found bool, err error) {
	found, err = c.Field(identifier, &value)
	return value, found, err
}
