package main

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"io"
	"reflect"
)

type User struct {
	ID       int
	Login    string
	RealName string `unpack:"-" json:"real_name"`
	Flags    int
}

type Unpacker interface {
	Unpack([]byte) error
}

// UnpackReflect decodes uint32 integers and length-prefixed strings in field order.
func UnpackReflect(u any, data []byte) error {
	val := reflect.ValueOf(u)
	if val.Kind() != reflect.Ptr || val.IsNil() {
		return fmt.Errorf("expected a non-nil pointer, got %T", u)
	}

	if unp, ok := u.(Unpacker); ok {
		return unp.Unpack(data)
	}

	val = val.Elem()
	if val.Kind() != reflect.Struct {
		return fmt.Errorf("expected a pointer to struct, got %T", u)
	}

	r := bytes.NewReader(data)

	for i := 0; i < val.NumField(); i++ {
		structField := val.Field(i)
		fieldMetadata := val.Type().Field(i)

		if fieldMetadata.Tag.Get("unpack") == "-" {
			continue
		}
		if !structField.CanSet() {
			return fmt.Errorf("field %s cannot be set", fieldMetadata.Name)
		}

		switch fieldMetadata.Type.Kind() {
		case reflect.Int:
			var value uint32
			if err := binary.Read(r, binary.LittleEndian, &value); err != nil {
				return fmt.Errorf("field %s: %w", fieldMetadata.Name, err)
			}
			structField.SetInt(int64(value))
		case reflect.String:
			var lenRaw uint32
			if err := binary.Read(r, binary.LittleEndian, &lenRaw); err != nil {
				return fmt.Errorf("field %s length: %w", fieldMetadata.Name, err)
			}

			dataRaw := make([]byte, lenRaw)
			if _, err := io.ReadFull(r, dataRaw); err != nil {
				return fmt.Errorf("field %s: %w", fieldMetadata.Name, err)
			}

			structField.SetString(string(dataRaw))
		default:
			return fmt.Errorf("bad type: %v for field %v", fieldMetadata.Type.Kind(), fieldMetadata.Name)
		}
	}

	return nil
}

func main() {
	/*
		// Little-endian uint32 ID, uint32 string length, string bytes, uint32 flags.
		perl -E '$b = pack("L L/a* L", 1_123_456, "sulaev", 16);
		print map { ord.", "  } split("", $b); '
	*/
	data := []byte{
		128, 36, 17, 0, // id

		6, 0, 0, 0, // login len
		115, 117, 108, 97, 101, 118, // login string

		16, 0, 0, 0, // flags
	}
	u := new(User)
	err := UnpackReflect(u, data)
	if err != nil {
		panic(err)
	}

	fmt.Printf("%#v\n", u)
}
