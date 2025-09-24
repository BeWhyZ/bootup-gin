package conf

import (
	"encoding/json"
	"errors"
	"fmt"
	"reflect"

	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
	"gopkg.in/yaml.v2"
)

type Encoding int

const (
	EncodingNone = iota
	EncodingJson
	EncodingYaml
	EncodingJSONPB
)

var DecodingFunc = map[Encoding](func([]byte, interface{}) error){
	EncodingJson:   json.Unmarshal,
	EncodingYaml:   yaml.Unmarshal,
	EncodingNone:   Echo,
	EncodingJSONPB: PBUnmarshal,
}

func Echo(bytes []byte, i interface{}) error {
	switch v := i.(type) {
	case *string:
		*v = string(bytes)
	default:
		return errors.New("data type is not string")
	}
	return nil
}

func PBUnmarshal(bytes []byte, i interface{}) error {
	msg, ok := i.(proto.Message)
	if !ok {
		return errors.New("Type is not PB ")
	}
	return protojson.Unmarshal(bytes, msg)
}

// loadConfig load config from dva, unmarshal it to
func loadConfig(dvaConfigName DvaKey, data interface{}, encoding Encoding) error {
	rv := reflect.ValueOf(data)
	if rv.Kind() != reflect.Ptr {
		return fmt.Errorf("data is not pointer, config: %v", dvaConfigName)
	}
	content, err := dvaClient.Get(string(dvaConfigName))
	if err != nil {
		return fmt.Errorf("fail to load dva config %v", dvaConfigName)
	}
	decodingFunc, ok := DecodingFunc[encoding]
	if !ok {
		return fmt.Errorf("fail to load dva config %v, encoding(%v) not found", dvaConfigName, encoding)
	}

	if err := decodingFunc([]byte(content), data); err != nil {
		return fmt.Errorf("fail to decode, encoding: %v, content: %v", encoding, content)
	}
	return nil
}
