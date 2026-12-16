package main

import (
	"fmt"
	"reflect"
)

func i2s(data, out any) error {
	dataVal := reflect.ValueOf(data)

	if (dataVal.Kind() != reflect.Map && dataVal.Kind() != reflect.Slice) || dataVal.IsNil() {
		return fmt.Errorf("data must be a non-nil map or slice")
	}

	outVal := reflect.ValueOf(out)
	outType := reflect.TypeOf(out)
	err := validateOutput(outVal)
	if err != nil {
		return err
	}

	outValElem := outVal.Elem()
	outTypeElem := outType.Elem()

	if outTypeElem.Kind() == reflect.Slice {
		if dataVal.Kind() != reflect.Slice {
			return fmt.Errorf("expected slice, got %s", dataVal.Kind())
		}

		dst := reflect.MakeSlice(outTypeElem, dataVal.Len(), dataVal.Len())

		for j := 0; j < dataVal.Len(); j++ {
			err := i2s(
				dataVal.Index(j).Interface(),
				dst.Index(j).Addr().Interface(),
			)
			if err != nil {
				return err
			}
		}

		outValElem.Set(dst)
		return nil
	}

	if outTypeElem.Kind() != reflect.Struct || dataVal.Kind() != reflect.Map {
		return fmt.Errorf("expected map -> struct, got %s -> %s",
			dataVal.Kind(), outTypeElem.Kind())
	}

	for i := 0; i < outTypeElem.NumField(); i++ {
		var field = outTypeElem.Field(i)
		var value = dataVal.MapIndex(reflect.ValueOf(field.Name))
		if !value.IsValid() || value.IsNil() {
			continue
		}

		switch field.Type.Kind() {
		case reflect.Struct, reflect.Slice:
			dst := outValElem.Field(i)
			if !dst.CanSet() {
				continue
			}

			err := i2s(value.Interface(), dst.Addr().Interface())
			if err != nil {
				return err
			}
			continue
		default:
			valE := value.Elem()
			if valE.CanConvert(field.Type) {
				valE = valE.Convert(field.Type)
			}

			if valT := valE.Type(); !valT.AssignableTo(field.Type) {
				return fmt.Errorf("can't assign %s to %s", valT, field.Type)
			}

			if e := outValElem.Field(i); e.CanSet() {
				outValElem.Field(i).Set(valE)
			}
		}
	}

	return nil
}

func main() {
	input := map[string]any{"success": true}

	type ResultInfo struct {
		Success bool
	}

	output := new(ResultInfo)

	err := i2s(input, output)
	if err != nil {
		fmt.Println("ERR =", err)
	} else {
		fmt.Println("OUTPUT =", *output)
	}
}

func validateOutput(outVal reflect.Value) error {
	if outVal.Kind() != reflect.Pointer || outVal.IsNil() {
		return fmt.Errorf("out must be a non-nil pointer")
	}
	return nil
}
