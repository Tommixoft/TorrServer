package bencode

import (
	"bytes"
	"strings"
	"testing"
)

type stringKinds struct {
	Text  string
	Bytes []byte
	Array [4]byte
	Count int `bencode:",ignore_unmarshal_type_error"`
}

func TestFalseStringLengthIsAnError(t *testing.T) {
	for _, field := range []string{"4:Text", "5:Bytes", "5:Array", "5:Count"} {
		for _, length := range []string{"1000", "2147483647", "8000000000", "9223372036854775807"} {
			var v stringKinds
			if err := Unmarshal([]byte("d"+field+length+":xe"), &v); err == nil {
				t.Errorf("%s with length %s was accepted", field, length)
			}
		}
	}
}

func TestStringsOfAnyLengthAreRead(t *testing.T) {
	for _, length := range []int{0, 1, stringReadSize - 1, stringReadSize, 3*stringReadSize + 7} {
		want := stringKinds{Text: strings.Repeat("a", length), Bytes: bytes.Repeat([]byte("b"), length), Array: [4]byte{1, 2, 3, 4}}
		var got stringKinds
		if err := Unmarshal(MustMarshal(want), &got); err != nil {
			t.Fatal(err)
		}
		if got.Text != want.Text || !bytes.Equal(got.Bytes, want.Bytes) || got.Bytes == nil || got.Array != want.Array {
			t.Errorf("strings of %d bytes changed", length)
		}
	}
}
