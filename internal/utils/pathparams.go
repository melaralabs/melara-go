package utils

import (
	"context"
	"errors"
	"fmt"
	"math/big"
	"net/url"
	"reflect"
	"strings"
	"time"

	"github.com/melaralabs/melara-go/internal/locales"
	"github.com/melaralabs/melara-go/optionalnullable"
	"github.com/melaralabs/melara-go/types"
)

func GenerateURL(_ context.Context, serverURL, path string, pathParams interface{}, globals interface{}) (string, error) {
	uri := strings.TrimSuffix(serverURL, "/") + path

	parsedParameters := map[string]string{}

	globalsAlreadyPopulated, err := populateParsedParameters(pathParams, globals, parsedParameters, []string{})
	if err != nil {
		return "", err
	}

	if globals != nil {
		_, err = populateParsedParameters(globals, nil, parsedParameters, globalsAlreadyPopulated)
		if err != nil {
			return "", err
		}
	}

	// TODO should we handle the case where there are no matching path params?
	return ReplaceParameters(uri, parsedParameters), nil
}

func populateParsedParameters(pathParams interface{}, globals interface{}, parsedParameters map[string]string, skipFields []string) ([]string, error) {
	pathParamsStructType, pathParamsValType := dereferencePointers(reflect.TypeOf(pathParams), reflect.ValueOf(pathParams))

	globalsAlreadyPopulated := []string{}

	for i := 0; i < pathParamsStructType.NumField(); i++ {
		fieldType := pathParamsStructType.Field(i)
		valType := pathParamsValType.Field(i)

		if contains(skipFields, fieldType.Name) {
			continue
		}

		requestTag := getRequestTag(fieldType)
		if requestTag != nil {
			continue
		}

		ppTag := parseParamTag(pathParamTagKey, fieldType, "simple", false)
		if ppTag == nil {
			continue
		}

		if globals != nil {
			var globalFound bool
			fieldType, valType, globalFound = populateFromGlobals(fieldType, valType, pathParamTagKey, globals)
			if globalFound {
				globalsAlreadyPopulated = append(globalsAlreadyPopulated, fieldType.Name)
			}
		}

		if ppTag.Serialization != "" {
			vals, err := populateSerializedParams(ppTag, fieldType.Type, valType)
			if err != nil {
				return nil, err
			}
			for k, v := range vals {
				if v == "." || v == ".." {
					return nil, errors.New(locales.InvalidPathParam)
				}
				parsedParameters[k] = url.PathEscape(v)
			}
		} else {
			// TODO: support other styles
			switch ppTag.Style {
			case "simple":
				simpleParams, err := getSimplePathParams(ppTag.ParamName, fieldType.Type, valType, ppTag.Explode, ppTag.AllowReserved)
				if err != nil {
					return nil, err
				}
				for k, v := range simpleParams {
					parsedParameters[k] = v
				}
			}
		}
	}

	return globalsAlreadyPopulated, nil
}

func getSimplePathParams(parentName string, objType reflect.Type, objValue reflect.Value, explode bool, allowReserved bool) (map[string]string, error) {
	pathParams := make(map[string]string)

	if isNil(objType, objValue) {
		return nil, nil
	}

	if objType.Kind() == reflect.Ptr {
		objType = objType.Elem()
		objValue = objValue.Elem()
	}

	switch objType.Kind() {
	case reflect.Array, reflect.Slice:
		if objValue.Len() == 0 {
			return nil, nil
		}
		var ppVals []string
		for i := 0; i < objValue.Len(); i++ {
			escaped, err := escapePathValue(objValue.Index(i).Interface(), allowReserved)
			if err != nil {
				return nil, err
			}
			ppVals = append(ppVals, escaped)
		}
		pathParams[parentName] = strings.Join(ppVals, ",")
	case reflect.Map:
		// check if optionalnullable.OptionalNullable[T]
		if nullableValue, ok := optionalnullable.AsOptionalNullable(objValue); ok {
			// Serialize the wrapped value using the rules for its own type
			if value, isSet := nullableValue.GetUntyped(); isSet && value != nil {
				innerValue := reflect.ValueOf(value)
				return getSimplePathParams(parentName, innerValue.Type(), innerValue, explode, allowReserved)
			}
			// If not set or explicitly null, return nil (skip parameter)
			return pathParams, nil
		}

		if objValue.Len() == 0 {
			return nil, nil
		}
		var ppVals []string
		objMap := objValue.MapRange()
		for objMap.Next() {
			escapedKey, err := escapePathValue(objMap.Key().String(), false)
			if err != nil {
				return nil, err
			}
			escapedVal, err := escapePathValue(objMap.Value().Interface(), allowReserved)
			if err != nil {
				return nil, err
			}
			if explode {
				ppVals = append(ppVals, fmt.Sprintf("%s=%s", escapedKey, escapedVal))
			} else {
				ppVals = append(ppVals, fmt.Sprintf("%s,%s", escapedKey, escapedVal))
			}
		}
		pathParams[parentName] = strings.Join(ppVals, ",")
	case reflect.Struct:
		switch objValue.Interface().(type) {
		case time.Time, types.Date, big.Int:
			escaped, err := escapePathValue(objValue.Interface(), allowReserved)
			if err != nil {
				return nil, err
			}
			pathParams[parentName] = escaped
		default:
			var ppVals []string
			for i := 0; i < objType.NumField(); i++ {
				fieldType := objType.Field(i)
				valType := objValue.Field(i)

				ppTag := parseParamTag(pathParamTagKey, fieldType, "simple", explode)
				if ppTag == nil {
					continue
				}

				if isNil(fieldType.Type, valType) {
					continue
				}

				if fieldType.Type.Kind() == reflect.Pointer {
					valType = valType.Elem()
				}

				valType, hasValue := unwrapOptionalNullable(valType)
				if !hasValue {
					continue
				}

				escapedKey, err := escapePathValue(ppTag.ParamName, false)
				if err != nil {
					return nil, err
				}
				escapedVal, err := escapePathValue(valType.Interface(), allowReserved)
				if err != nil {
					return nil, err
				}
				if explode {
					ppVals = append(ppVals, fmt.Sprintf("%s=%s", escapedKey, escapedVal))
				} else {
					ppVals = append(ppVals, fmt.Sprintf("%s,%s", escapedKey, escapedVal))
				}
			}
			pathParams[parentName] = strings.Join(ppVals, ",")
		}
	default:
		escaped, err := escapePathValue(objValue.Interface(), allowReserved)
		if err != nil {
			return nil, err
		}
		pathParams[parentName] = escaped
	}

	return pathParams, nil
}
