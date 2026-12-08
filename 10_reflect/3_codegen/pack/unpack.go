package main

import "fmt"

//go:generate go run ../gen $GOFILE unmarshaller.go

// cgen: binpack
type User struct {
	ID       int
	Login    string
	RealName string `cgen:"-"`
	Flags    int
}

type Avatar struct {
	ID  int
	URL string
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

	u := User{}
	if err := u.Unpack(data); err != nil {
		panic(err)
	}
	fmt.Printf("Unpacked user %#v\n", u)
}
