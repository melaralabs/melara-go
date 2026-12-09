package utils

import (
	"bytes"
	"context"
	"fmt"
	"github.com/melaralabs/melara-go/internal/locales"
	"io"
	"math/big"
	"mime"
	"mime/multipart"
	"net/textproto"
	"net/url"
	"path/filepath"
	"reflect"
	"regexp"
	"strings"
	"time"
	"unicode"

	"github.com/melaralabs/melara-go/optionalnullable"
	"github.com/melaralabs/melara-go/types"
)

const (
	requestTagKey       = "request"
	multipartFormTagKey = "multipartForm"
	formTagKey          = "form"
)

var (
	jsonEncodingRegex       = regexp.MustCompile(`^(application|text)\/([^+]+\+)*json.*`)
	multipartEncodingRegex  = regexp.MustCompile(`^multipart\/.*`)
	urlEncodedEncodingRegex = regexp.MustCompile(`^application\/x-www-form-urlencoded.*`)
)

func SerializeRequestBody(_ context.Context, request interface{}, nullable, optional bool, requestFieldName, serializationMethod, tag string) (io.Reader, string, error) {
	bodyReader, contentType, err := serializeRequestBody(request, nullable, optional, requestFieldName, serializationMethod, tag)
	if err != nil {
		return nil, "", fmt.Errorf(locales.ErrorSerializingRequestBody, err)
	}

	if bodyReader == nil && !optional {
		return nil, "", fmt.Errorf(locales.RequestBodyIsRequired)
	}

	return bodyReader, contentType, nil
}

func serializeRequestBody(request interface{}, nullable, optional bool, requestFieldName, serializationMethod, tag string) (io.Reader, string, error) {
	requestStructType := reflect.TypeOf(request)
	requestValType := reflect.ValueOf(request)

	if isNil(requestStructType, requestValType) {
		if !nullable && optional {
			return nil, "", nil
		}

		return serializeContentType(requestFieldName, SerializationMethodToContentType[serializationMethod], requestValType, tag)
	}

	if requestStructType.Kind() == reflect.Pointer {
		requestStructType = requestStructType.Elem()
		requestValType = requestValType.Elem()
	}

	if requestStructType.Kind() != reflect.Struct {
		return serializeContentType(requestFieldName, SerializationMethodToContentType[serializationMethod], requestValType, tag)
	}

	requestField, ok := requestStructType.FieldByName(requestFieldName)

	if ok {
		tag := getRequestTag(requestField)
		if tag != nil {
			// request object (non-flattened)
			requestVal := requestValType.FieldByName(requestFieldName)
			val := reflect.ValueOf(requestVal.Interface())
			if isNil(requestField.Type, requestVal) {
				if !nullable && optional {
					return nil, "", nil
				}

				return serializeContentType(requestFieldName, tag.MediaType, val, string(requestField.Tag))
			}

			return serializeContentType(requestFieldName, tag.MediaType, val, string(requestField.Tag))
		}
	}

	// flattened request object
	return serializeContentType(requestFieldName, SerializationMethodToContentType[serializationMethod], reflect.ValueOf(request), tag)
}

func serializeContentType(fieldName string, mediaType string, val reflect.Value, tag string) (io.Reader, string, error) {
	buf := &bytes.Buffer{}

	if isNil(val.Type(), val) {
		// TODO: what does a null mean for other content types? Just returning an empty buffer for now
		if jsonEncodingRegex.MatchString(mediaType) {
			if _, err := buf.Write([]byte("null")); err != nil {
				return nil, "", err
			}
		}

		return buf, mediaType, nil
	}

	switch {
	case jsonEncodingRegex.MatchString(mediaType):
		data, err := MarshalJSON(val.Interface(), reflect.StructTag(tag), true)
		if err != nil {
			return nil, "", err
		}

		if _, err := buf.Write(data); err != nil {
			return nil, "", err
		}
	case multipartEncodingRegex.MatchString(mediaType):
		var err error
		mediaType, err = encodeMultipartFormData(buf, val.Interface())
		if err != nil {
			return nil, "", err
		}
	case urlEncodedEncodingRegex.MatchString(mediaType):
		if err := encodeFormData(fieldName, buf, val.Interface()); err != nil {
			return nil, "", err
		}
	case val.Type().Implements(reflect.TypeOf((*io.Reader)(nil)).Elem()):
		return val.Interface().(io.Reader), mediaType, nil
	default:
		val = reflect.Indirect(val)

		switch {
		case val.Type().Kind() == reflect.String:
			if _, err := buf.WriteString(valToString(val.Interface())); err != nil {
				return nil, "", err
			}
		case reflect.TypeOf(val.Interface()) == reflect.TypeOf([]byte(nil)):
			if _, err := buf.Write(val.Interface().([]byte)); err != nil {
				return nil, "", err
			}
		default:
			return nil, "", fmt.Errorf(locales.InvalidRequestBodyTypeForMediaType, val.Type(), mediaType)
		}
	}

	return buf, mediaType, nil
}

func encodeMultipartFormData(w io.Writer, data interface{}) (string, error) {
	requestStructType := reflect.TypeOf(data)
	requestValType := reflect.ValueOf(data)

	if requestStructType.Kind() == reflect.Pointer {
		requestStructType = requestStructType.Elem()
		requestValType = requestValType.Elem()
	}

	writer := multipart.NewWriter(w)

	for i := 0; i < requestStructType.NumField(); i++ {
		field := requestStructType.Field(i)
		fieldType := field.Type
		valType := requestValType.Field(i)

		if isNil(fieldType, valType) {
			continue
		}

		if fieldType.Kind() == reflect.Pointer {
			fieldType = fieldType.Elem()
			valType = valType.Elem()
		}

		tag := parseMultipartFormTag(field)

		// Only JSON-tagged parts can carry an explicit null; elsewhere unset, typed-nil and
		// null wrappers are omitted.
		if nullableValue, ok := optionalnullable.AsOptionalNullable(valType); ok {
			inner, isSet := nullableValue.GetUntyped()
			if !isSet {
				continue
			}

			if inner == nil {
				if !tag.JSON {
					continue
				}
			} else {
				valType = reflect.ValueOf(inner)
				fieldType = valType.Type()

				if isNil(fieldType, valType) {
					continue
				}

				if fieldType.Kind() == reflect.Pointer {
					fieldType = fieldType.Elem()
					valType = valType.Elem()
				}
			}
		}

		if tag.File {
			switch fieldType.Kind() {
			case reflect.Slice, reflect.Array:
				for i := 0; i < valType.Len(); i++ {
					arrayVal := valType.Index(i)

					if err := encodeMultipartFormDataFile(writer, tag.Name, arrayVal.Type(), arrayVal); err != nil {
						writer.Close()
						return "", err
					}
				}
			default:
				if err := encodeMultipartFormDataFile(writer, tag.Name, fieldType, valType); err != nil {
					writer.Close()
					return "", err
				}
			}
		} else if tag.JSON {
			jw, err := writer.CreateFormField(tag.Name)
			if err != nil {
				writer.Close()
				return "", err
			}
			d, err := MarshalJSON(valType.Interface(), field.Tag, true)
			if err != nil {
				writer.Close()
				return "", err
			}
			if _, err := jw.Write(d); err != nil {
				writer.Close()
				return "", err
			}
		} else {
			switch fieldType.Kind() {
			case reflect.Slice, reflect.Array:
				values := parseDelimitedArray(true, valType, ",")
				for _, v := range values {
					if err := writer.WriteField(tag.Name, v); err != nil {
						writer.Close()
						return "", err
					}
				}
			default:
				if err := writer.WriteField(tag.Name, valToString(valType.Interface())); err != nil {
					writer.Close()
					return "", err
				}
			}
		}
	}

	if err := writer.Close(); err != nil {
		return "", err
	}

	return writer.FormDataContentType(), nil
}

func encodeMultipartFormDataFile(w *multipart.Writer, fieldName string, fieldType reflect.Type, valType reflect.Value) error {
	if fieldType.Kind() != reflect.Struct {
		return fmt.Errorf(locales.InvalidTypeForMultipartFormDataFile, valType.Type())
	}

	var fileName, declared string
	var reader io.Reader

	for i := 0; i < fieldType.NumField(); i++ {
		field := fieldType.Field(i)
		val := valType.Field(i)

		tag := parseMultipartFormTag(field)
		if !tag.Content && tag.Name == "" {
			continue
		}

		switch {
		case tag.Content && val.CanInterface():
			// A type switch, so that content nobody set, even a nil pointer, is refused below and not a panic.
			switch content := val.Interface().(type) {
			case []byte:
				reader = bytes.NewReader(content)
			case io.Reader:
				if pointer := reflect.ValueOf(content); pointer.Kind() != reflect.Pointer || !pointer.IsNil() {
					reader = content
				}
			}
		case tag.Name == "contentType":
			if value, ok := val.Interface().(*string); ok && value != nil {
				declared = *value
			}
		default:
			fileName = val.String()
		}
	}

	if fileName == "" || reader == nil {
		return fmt.Errorf(locales.InvalidMultipartFormDataFile)
	}

	// Detect content type based on file extension
	contentType := mime.TypeByExtension(filepath.Ext(fileName))
	if contentType == "" {
		contentType = "application/octet-stream"
	}
	if declared != "" {
		// A line break in the declared value must never reach a part header.
		mediaType, params, err := mime.ParseMediaType(declared)
		if err != nil || !strings.Contains(mediaType, "/") ||
			strings.ContainsFunc(declared, unicode.IsControl) {
			return fmt.Errorf(locales.InvalidMultipartFormDataFile)
		}
		formatted := mime.FormatMediaType(mediaType, params)
		if formatted == "" {
			return fmt.Errorf(locales.InvalidMultipartFormDataFile)
		}
		contentType = formatted
	}

	// Create multipart header with proper content type
	h := make(textproto.MIMEHeader)
	h.Set("Content-Disposition", fmt.Sprintf(`form-data; name="%s"; filename="%s"`, fieldName, escapeFileName(fileName)))
	h.Set("Content-Type", contentType)

	fw, err := w.CreatePart(h)
	if err != nil {
		return err
	}
	if _, err := io.Copy(fw, reader); err != nil {
		return err
	}

	// Reset seek position to 0 if the reader supports seeking
	if seeker, ok := reader.(io.Seeker); ok {
		if _, err := seeker.Seek(0, io.SeekStart); err != nil {
			return err
		}
	}

	return nil
}

func encodeFormData(fieldName string, w io.Writer, data interface{}) error {
	requestType := reflect.TypeOf(data)
	requestValType := reflect.ValueOf(data)

	if requestType.Kind() == reflect.Pointer {
		requestType = requestType.Elem()
		requestValType = requestValType.Elem()
	}

	dataValues := url.Values{}

	switch requestType.Kind() {
	case reflect.Struct:
		for i := 0; i < requestType.NumField(); i++ {
			field := requestType.Field(i)
			fieldType := field.Type
			valType := requestValType.Field(i)

			if isNil(fieldType, valType) {
				continue
			}

			if fieldType.Kind() == reflect.Pointer {
				fieldType = fieldType.Elem()
				valType = valType.Elem()
			}

			tag := parseFormTag(field)

			// Only JSON-tagged parts can carry an explicit null; elsewhere unset, typed-nil and
			// null wrappers are omitted.
			if nullableValue, ok := optionalnullable.AsOptionalNullable(valType); ok {
				inner, isSet := nullableValue.GetUntyped()
				if !isSet {
					continue
				}

				if inner == nil {
					if !tag.JSON {
						continue
					}
				} else {
					valType = reflect.ValueOf(inner)
					fieldType = valType.Type()

					if isNil(fieldType, valType) {
						continue
					}

					if fieldType.Kind() == reflect.Pointer {
						fieldType = fieldType.Elem()
						valType = valType.Elem()
					}
				}
			}

			if tag.JSON {
				data, err := MarshalJSON(valType.Interface(), field.Tag, true)
				if err != nil {
					return err
				}
				dataValues.Set(tag.Name, string(data))
			} else {
				switch tag.Style {
				// TODO: support other styles
				case "form":
					values := populateForm(tag.Name, tag.Explode, fieldType, valType, ",", nil, nil, func(sf reflect.StructField) string {
						tag := parseFormTag(field)
						if tag == nil {
							return ""
						}

						return tag.Name
					})
					for k, v := range values {
						for _, vv := range v {
							dataValues.Add(k, vv)
						}
					}
				}
			}
		}
	case reflect.Map:
		// check if optionalnullable.OptionalNullable[T]
		if nullableValue, ok := optionalnullable.AsOptionalNullable(requestValType); ok {
			// Serialize the wrapped value using the rules for its own type
			if value, isSet := nullableValue.GetUntyped(); isSet && value != nil {
				innerValue := reflect.ValueOf(value)

				switch innerValue.Kind() {
				case reflect.Map, reflect.Struct:
					switch innerValue.Interface().(type) {
					case time.Time, types.Date, big.Int:
					default:
						return encodeFormData(fieldName, w, value)
					}
				}

				values := populateForm(fieldName, false, innerValue.Type(), innerValue, ",", nil, nil, func(sf reflect.StructField) string {
					tag := parseFormTag(sf)
					if tag == nil {
						return ""
					}

					return tag.Name
				})
				for k, v := range values {
					for _, vv := range v {
						dataValues.Add(k, vv)
					}
				}

				break
			}
			// If not set or explicitly null, skip adding to form
			break
		}

		// Handle regular map
		for _, k := range requestValType.MapKeys() {
			v := requestValType.MapIndex(k)
			dataValues.Set(fmt.Sprintf("%v", k.Interface()), valToString(v.Interface()))
		}
	case reflect.Slice, reflect.Array:
		for i := 0; i < requestValType.Len(); i++ {
			v := requestValType.Index(i)
			dataValues.Set(fieldName, valToString(v.Interface()))
		}
	}

	if _, err := w.Write([]byte(dataValues.Encode())); err != nil {
		return err
	}

	return nil
}

type requestTag struct {
	MediaType string
}

func getRequestTag(field reflect.StructField) *requestTag {
	// example `request:"mediaType=multipart/form-data"`
	values := parseStructTag(requestTagKey, field)
	if values == nil {
		return nil
	}

	tag := &requestTag{
		MediaType: "application/octet-stream",
	}

	for k, v := range values {
		switch k {
		case "mediaType":
			tag.MediaType = v
		}
	}

	return tag
}

type multipartFormTag struct {
	File    bool
	Content bool
	JSON    bool
	Name    string
}

func parseMultipartFormTag(field reflect.StructField) *multipartFormTag {
	// example `multipartForm:"name=file"`
	values := parseStructTag(multipartFormTagKey, field)

	tag := &multipartFormTag{}

	for k, v := range values {
		switch k {
		case "file":
			tag.File = v == "true"
		case "content":
			tag.Content = v == "true"
		case "name":
			tag.Name = v
		case "json":
			tag.JSON = v == "true"
		}
	}

	return tag
}

type formTag struct {
	Name    string
	JSON    bool
	Style   string
	Explode bool
}

func parseFormTag(field reflect.StructField) *formTag {
	// example `form:"name=propName,style=spaceDelimited,explode"`
	values := parseStructTag(formTagKey, field)

	tag := &formTag{
		Style:   "form",
		Explode: true,
	}

	for k, v := range values {
		switch k {
		case "name":
			tag.Name = v
		case "json":
			tag.JSON = v == "true"
		case "style":
			tag.Style = v
		case "explode":
			tag.Explode = v == "true"
		}
	}

	return tag
}

// A quote or line break in a file name must not end the header it sits in.
func escapeFileName(name string) string {
	var escaped strings.Builder
	for _, char := range name {
		switch {
		case char == '"':
			escaped.WriteString("%22")
		case char == '\\':
			escaped.WriteString(`\\`)
		case char < 0x20 && char != 0x1b:
			fmt.Fprintf(&escaped, "%%%02X", char)
		default:
			escaped.WriteRune(char)
		}
	}
	return escaped.String()
}
