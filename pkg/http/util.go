package http

import (
	"encoding/json"
	"fmt"
	"net/url"
	"reflect"
	"strings"

	"github.com/pkg/errors"
)

// StructToURLValues 将struct 转成 url.Values
func StructToURLValues(in interface{}) (url.Values, error) {
	if in == nil {
		return url.Values{}, nil
	}
	out := url.Values{}
	s := reflect.ValueOf(in)
	if s.Kind() == reflect.Ptr {
		s = s.Elem()
	}
	// we only accept structs
	if s.Kind() != reflect.Struct {
		return nil, fmt.Errorf("ToMap only accepts structs; got %T", s)
	}
	typeOfT := s.Type()

	for i := 0; i < s.NumField(); i++ {
		f := s.Field(i)
		switch f.Kind() {
		// for embedded struct
		case reflect.Struct:
			sub_out, _ := StructToURLValues(f.Interface())
			for subFieldName, values := range sub_out {
				out.Set(subFieldName, values[0])
			}
		default:
			jsonFieldName := typeOfT.Field(i).Tag.Get("json")
			if len(jsonFieldName) < 1 || jsonFieldName == "-" || f.Interface() == nil {
				continue
			}
			if jsonFieldName == "<<" {
				vs, err := StructToURLValues(f.Interface())
				if err != nil {
					return nil, err
				}
				for k, v := range vs {
					out.Set(k, v[0])
				}
				continue
			} else if strings.HasSuffix(jsonFieldName, ",>>") {
				jsonFieldName = strings.TrimSuffix(jsonFieldName, ",>>")
				data, err := json.Marshal(f.Interface())
				if err != nil {
					return nil, err
				}
				out.Set(jsonFieldName, string(data))
				continue
			}
			jsonFieldName = strings.TrimSuffix(jsonFieldName, ",omitempty")
			out.Set(jsonFieldName, fmt.Sprintf("%v", f.Interface()))
		}
	}
	return out, nil
}

// StructToJsonURLValues 将struct 转成 url.Values
func StructToJsonURLValues(in interface{}) (url.Values, error) {
	if in == nil {
		return url.Values{}, nil
	}
	encoded, err := json.Marshal(in)
	if err != nil {
		return nil, err
	}

	var tmpHolder map[string]interface{}
	if err := json.Unmarshal(encoded, &tmpHolder); err != nil {
		return nil, err
	}
	out := url.Values{}
	for key, val := range tmpHolder {
		encoded, err := json.Marshal(val)
		if err != nil {
			return nil, err
		}
		out.Set(key, strings.Trim(string(encoded), `"`))
	}

	return out, nil
}

func GetURLWithQuery(urlString string, params interface{}, useJson ...bool) (string, error) {
	u, err := url.Parse(urlString)
	if err != nil {
		return "", errors.Wrap(err, "fail to parse url")
	}

	query := u.Query()
	var values url.Values
	if len(useJson) > 0 {
		values, err = StructToJsonURLValues(params)
	} else {
		values, err = StructToURLValues(params)
	}
	if err != nil {
		return "", errors.Wrap(err, "fail to generate get params")
	}

	for key, values := range values {
		if values[0] != "" {
			query.Set(key, values[0])
		}
	}
	u.RawQuery = query.Encode()
	return u.String(), nil
}
