package main

import (
	"fmt"
	"reflect"
)

type Login string

type User struct {
	ID       int
	RealName string `unpack:"-"`
	Login    Login
	Flags    int
}

func PrintReflect(u any) error {
	val := reflect.ValueOf(u)

	if val.Kind() == reflect.Ptr {
		val = val.Elem()
	}
	if !val.IsValid() || val.Kind() != reflect.Struct {
		return fmt.Errorf("expected a struct or non-nil pointer to struct, got %T", u)
	}

	fmt.Println(val.Type(), val.Kind())

	fmt.Printf("%T has %d fields:\n", u, val.NumField())
	for i := 0; i < val.NumField(); i++ {
		structField := val.Field(i)
		fieldMetadata := val.Type().Field(i)

		fmt.Printf("\tname=%v, type=%v, value=%v, tag=`%v`\n",
			fieldMetadata.Name,
			fieldMetadata.Type,
			structField,
			fieldMetadata.Tag,
		)
	}
	return nil
}

func main() {
	u := User{
		ID:       42,
		RealName: "rvasily",
		Flags:    32,
	}
	fmt.Printf("%#v\n", u)
	err := PrintReflect(u)
	if err != nil {
		panic(err)
	}
}
