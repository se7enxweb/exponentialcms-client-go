package exponentialcms

import (
	"bytes"
	"encoding/json"
)

// Field reads the field identifier of the content into v: a pointer to a value type of the contract (*Image,
// *RichText, *[]ContentReference ...) or to anything encoding/json reads. found is false when the content has no
// such field or its value is null; v is then left alone.
func (c *ContentBase) Field(identifier string, v any) (found bool, err error) {
	raw, ok := c.Fields[identifier]
	if !ok || len(raw) == 0 || bytes.Equal(bytes.TrimSpace(raw), []byte("null")) {
		return false, nil
	}
	if err := json.Unmarshal(raw, v); err != nil {
		return true, err
	}
	return true, nil
}

// FieldValue reads the field identifier of the content as a T, like [ContentBase.Field]:
//
//	image, found, err := exponentialcms.FieldValue[exponentialcms.Image](content, "image")
func FieldValue[T any](c *ContentBase, identifier string) (value T, found bool, err error) {
	found, err = c.Field(identifier, &value)
	return value, found, err
}
